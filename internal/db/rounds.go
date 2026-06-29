package db

import (
	"database/sql"
	"fmt"
	"time"

	"ardoise/internal/models"
)

type AddonInput struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type RoundInput struct {
	ItemId    int          `json:"item_id"`
	VariantId *int         `json:"variant_id"`
	Quantity  int          `json:"quantity"`
	Note      string       `json:"note"`
	Addons    []AddonInput `json:"addons"`
}

func nullableClientId(clientId string) any {
	if clientId == "" {
		return nil
	}

	return clientId
}

func getRoundByClientId(db *sql.DB, clientId string) (models.Round, error) {
	var r models.Round
	err := db.QueryRow(
		`SELECT id, tab_id, round_num, waiter_id, status, created_at, sub_total
		FROM rounds
		WHERE client_id = ?`,
		clientId,
	).Scan(&r.Id, &r.TabId, &r.RoundNum, &r.WaiterId, &r.Status, &r.CreatedAt, &r.SubTotal)
	if err != nil {
		return models.Round{}, err
	}

	rows, err := db.Query(
		`SELECT id, item_id, item_name, variant_id, variant_name, price, quantity, line_total, note
		FROM round_items
		WHERE round_id = ?`,
		r.Id,
	)
	if err != nil {
		return models.Round{}, fmt.Errorf("failed to fetch round items: %w", err)
	}
	defer rows.Close()

	r.Items = []models.RoundItem{}
	for rows.Next() {
		var item models.RoundItem
		var variantId sql.NullInt64
		var note sql.NullString
		item.RoundId = r.Id
		if err := rows.Scan(
			&item.Id, &item.ItemId, &item.ItemName,
			&variantId, &item.VariantName,
			&item.Price, &item.Quantity, &item.LineTotal, &note,
		); err != nil {
			return models.Round{}, fmt.Errorf("failed to scan round item: %w", err)
		}

		item.VariantId = scanNullInt(variantId)
		if n := scanNullString(note); n != nil {
			item.Note = *n
		}

		addonRows, err := db.Query(
			`SELECT id, round_item_id, addon_name, quantity
			FROM round_item_addons
			WHERE round_item_id = ?`,
			item.Id,
		)
		if err != nil {
			return models.Round{}, fmt.Errorf("failed to fetch addons for round item %d: %w", item.Id, err)
		}

		item.Addons = []models.RoundItemAddon{}
		for addonRows.Next() {
			var a models.RoundItemAddon
			if err := addonRows.Scan(&a.Id, &a.RoundItemId, &a.AddonName, &a.Quantity); err != nil {
				addonRows.Close()
				return models.Round{}, fmt.Errorf("failed to scan round item addon: %w", err)
			}

			item.Addons = append(item.Addons, a)
		}

		addonRows.Close()

		r.Items = append(r.Items, item)
	}

	return r, rows.Err()
}

func CreateRound(db *sql.DB, tabId, waiterId int, inputs []RoundInput, clientId string) (models.Round, bool, error) {
	if clientId != "" {
		existing, err := getRoundByClientId(db, clientId)
		if err == nil {
			return existing, true, nil
		}

		if err != sql.ErrNoRows {
			return models.Round{}, false, fmt.Errorf("failed to check for existing round: %w", err)
		}
	}

	now := time.Now()
	tx, err := db.Begin()
	if err != nil {
		return models.Round{}, false, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var roundNum int
	err = tx.QueryRow(
		`SELECT COALESCE(MAX(round_num), 0) + 1
		FROM rounds
		WHERE tab_id = ?`,
		tabId,
	).Scan(&roundNum)
	if err != nil {
		return models.Round{}, false, fmt.Errorf("failed to get round number: %w", err)
	}

	var subTotal int
	var roundItems []models.RoundItem
	for _, input := range inputs {
		var itemName string
		var itemPrice int
		err := tx.QueryRow(
			`SELECT name, price
			FROM items
			WHERE id = ?`,
			input.ItemId,
		).Scan(&itemName, &itemPrice)
		if err != nil {
			return models.Round{}, false, fmt.Errorf("failed to fetch item %d: %w", input.ItemId, err)
		}

		var variantId *int
		var variantName string
		effectivePrice := itemPrice
		if input.VariantId != nil {
			var vName string
			var vPrice sql.NullInt64
			var vPriceMod sql.NullString
			err := tx.QueryRow(
				`SELECT name, price, price_mod
				FROM item_variants
				WHERE id = ? AND item_id = ?`,
				input.VariantId, input.ItemId,
			).Scan(&vName, &vPrice, &vPriceMod)
			if err != nil {
				return models.Round{}, false, fmt.Errorf("failed to fetch variant %d: %w", *input.VariantId, err)
			}

			variantId = input.VariantId
			variantName = vName
			effectivePrice = models.ComputePrice(itemPrice, scanNullInt(vPrice), scanNullString(vPriceMod))
		}

		lineTotal := effectivePrice * input.Quantity
		addons := []models.RoundItemAddon{}
		roundItems = append(roundItems, models.RoundItem{
			ItemId:      input.ItemId,
			ItemName:    itemName,
			VariantId:   variantId,
			VariantName: variantName,
			Price:       effectivePrice,
			Quantity:    input.Quantity,
			LineTotal:   lineTotal,
			Note:        input.Note,
			Addons:      addons,
		})
		subTotal += lineTotal
	}

	result, err := tx.Exec(
		`INSERT INTO rounds (tab_id, round_num, waiter_id, created_at, sub_total, client_id)
		VALUES (?, ?, ?, ?, ?, ?)`,
		tabId, roundNum, waiterId, now, subTotal, nullableClientId(clientId),
	)
	if err != nil {
		return models.Round{}, false, fmt.Errorf("failed to insert round: %w", err)
	}

	roundId, err := result.LastInsertId()
	if err != nil {
		return models.Round{}, false, fmt.Errorf("failed to get round id: %w", err)
	}

	for i, item := range roundItems {
		var note *string
		if item.Note != "" {
			note = &item.Note
		}

		res, err := tx.Exec(
			`INSERT INTO round_items
			(round_id, item_id, item_name, variant_id, variant_name, price, quantity, line_total, note)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			roundId, item.ItemId, item.ItemName, item.VariantId, item.VariantName,
			item.Price, item.Quantity, item.LineTotal, note,
		)
		if err != nil {
			return models.Round{}, false, fmt.Errorf("failed to insert round item: %w", err)
		}

		roundItemId, _ := res.LastInsertId()
		roundItems[i].Id = int(roundItemId)
		roundItems[i].RoundId = int(roundId)

		for _, addon := range inputs[i].Addons {
			if addon.Name == "" || addon.Quantity <= 0 {
				continue
			}

			_, err = tx.Exec(
				`INSERT INTO round_item_addons (round_item_id, addon_name, quantity)
				VALUES (?, ?, ?)`,
				int(roundItemId), addon.Name, addon.Quantity,
			)
			if err != nil {
				return models.Round{}, false, fmt.Errorf("failed to insert addon: %w", err)
			}

			roundItems[i].Addons = append(roundItems[i].Addons, models.RoundItemAddon{
				AddonName: addon.Name,
				Quantity:  addon.Quantity,
			})
		}
	}

	_, err = tx.Exec(
		`UPDATE tabs
		SET total = total + ?
		WHERE id = ?`,
		subTotal,
		tabId,
	)
	if err != nil {
		return models.Round{}, false, fmt.Errorf("failed to update tab total: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.Round{}, false, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return models.Round{
		Id:        int(roundId),
		TabId:     tabId,
		RoundNum:  roundNum,
		WaiterId:  waiterId,
		Status:    "active",
		CreatedAt: now,
		Items:     roundItems,
		SubTotal:  subTotal,
	}, false, nil
}

func CreateTabWithRound(db *sql.DB, tabName string, waiterId int, inputs []RoundInput, clientId string) (models.Tab, models.Round, bool, error) {
	if clientId != "" {
		existingRound, err := getRoundByClientId(db, clientId)
		if err == nil {
			existingTab, err := GetTab(db, existingRound.TabId)
			if err != nil {
				return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to fetch tab for replayed round: %w", err)
			}

			return existingTab, existingRound, true, nil
		}

		if err != sql.ErrNoRows {
			return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to check for existing round: %w", err)
		}
	}

	now := time.Now()

	tx, err := db.Begin()
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	datePrefix := now.Format("060102")
	var count int
	err = tx.QueryRow(
		`SELECT COUNT(*) FROM tabs WHERE display_id LIKE ?`,
		datePrefix+"%",
	).Scan(&count)
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to count today's tabs: %w", err)
	}

	displayId := fmt.Sprintf("%s-%03d", datePrefix, count+1)
	if tabName == "" {
		tabName = displayId
	}

	result, err := tx.Exec(
		`INSERT INTO tabs (display_id, name, waiter_id, status, opened_at, total)
		VALUES (?, ?, ?, 'active', ?, 0)`,
		displayId, tabName, waiterId, now,
	)
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to insert tab: %w", err)
	}

	tabId, err := result.LastInsertId()
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to get tab id: %w", err)
	}

	tab := models.Tab{
		Id:        int(tabId),
		DisplayId: displayId,
		Name:      tabName,
		WaiterId:  waiterId,
		Status:    "active",
		OpenedAt:  now,
		Total:     0,
	}

	var subTotal int
	var roundItems []models.RoundItem
	for _, input := range inputs {
		var itemName string
		var itemPrice int
		err := tx.QueryRow(
			`SELECT name, price FROM items WHERE id = ?`,
			input.ItemId,
		).Scan(&itemName, &itemPrice)
		if err != nil {
			return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to fetch item %d: %w", input.ItemId, err)
		}

		var variantId *int
		var variantName string
		effectivePrice := itemPrice
		if input.VariantId != nil {
			var vName string
			var vPrice sql.NullInt64
			var vPriceMod sql.NullString
			err := tx.QueryRow(
				`SELECT name, price, price_mod FROM item_variants WHERE id = ? AND item_id = ?`,
				input.VariantId, input.ItemId,
			).Scan(&vName, &vPrice, &vPriceMod)
			if err != nil {
				return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to fetch variant %d: %w", *input.VariantId, err)
			}
			variantId = input.VariantId
			variantName = vName
			effectivePrice = models.ComputePrice(itemPrice, scanNullInt(vPrice), scanNullString(vPriceMod))
		}

		lineTotal := effectivePrice * input.Quantity
		addons := []models.RoundItemAddon{}
		roundItems = append(roundItems, models.RoundItem{
			ItemId:      input.ItemId,
			ItemName:    itemName,
			VariantId:   variantId,
			VariantName: variantName,
			Price:       effectivePrice,
			Quantity:    input.Quantity,
			LineTotal:   lineTotal,
			Note:        input.Note,
			Addons:      addons,
		})
		subTotal += lineTotal
	}

	result, err = tx.Exec(
		`INSERT INTO rounds (tab_id, round_num, waiter_id, created_at, sub_total, client_id)
		VALUES (?, 1, ?, ?, ?, ?)`,
		tabId, waiterId, now, subTotal, nullableClientId(clientId),
	)
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to insert round: %w", err)
	}

	roundId, err := result.LastInsertId()
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to get round id: %w", err)
	}

	for i, item := range roundItems {
		var note *string
		if item.Note != "" {
			note = &item.Note
		}
		res, err := tx.Exec(
			`INSERT INTO round_items
			(round_id, item_id, item_name, variant_id, variant_name, price, quantity, line_total, note)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			roundId, item.ItemId, item.ItemName, item.VariantId, item.VariantName,
			item.Price, item.Quantity, item.LineTotal, note,
		)
		if err != nil {
			return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to insert round item: %w", err)
		}

		roundItemId, _ := res.LastInsertId()
		roundItems[i].Id = int(roundItemId)
		roundItems[i].RoundId = int(roundId)

		for _, addon := range inputs[i].Addons {
			if addon.Name == "" || addon.Quantity <= 0 {
				continue
			}
			_, err = tx.Exec(
				`INSERT INTO round_item_addons (round_item_id, addon_name, quantity)
				VALUES (?, ?, ?)`,
				int(roundItemId), addon.Name, addon.Quantity,
			)
			if err != nil {
				return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to insert addon: %w", err)
			}

			roundItems[i].Addons = append(roundItems[i].Addons, models.RoundItemAddon{
				AddonName: addon.Name,
				Quantity:  addon.Quantity,
			})
		}
	}

	_, err = tx.Exec(
		`UPDATE tabs SET total = total + ? WHERE id = ?`,
		subTotal, tabId,
	)
	if err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to update tab total: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.Tab{}, models.Round{}, false, fmt.Errorf("failed to commit transaction: %w", err)
	}

	tab.Total = subTotal
	round := models.Round{
		Id:        int(roundId),
		TabId:     int(tabId),
		RoundNum:  1,
		WaiterId:  waiterId,
		Status:    "active",
		CreatedAt: now,
		Items:     roundItems,
		SubTotal:  subTotal,
	}

	return tab, round, false, nil
}

func CancelRound(db *sql.DB, roundId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var subTotal int
	var tabId int
	err = tx.QueryRow(
		`SELECT sub_total, tab_id FROM rounds
		WHERE id = ? AND status = 'active'`,
		roundId,
	).Scan(&subTotal, &tabId)
	if err == sql.ErrNoRows {
		return fmt.Errorf("round %d not found or already closed", roundId)
	}

	if err != nil {
		return fmt.Errorf("failed to fetch round: %w", err)
	}

	_, err = tx.Exec(
		`DELETE FROM round_item_addons
		WHERE round_item_id IN (
			SELECT id FROM round_items WHERE round_id = ?
		)`,
		roundId,
	)
	if err != nil {
		return fmt.Errorf("failed to delete round item addons: %w", err)
	}

	_, err = tx.Exec(`DELETE FROM round_items WHERE round_id = ?`, roundId)
	if err != nil {
		return fmt.Errorf("failed to delete round items: %w", err)
	}

	_, err = tx.Exec(`DELETE FROM rounds WHERE id = ?`, roundId)
	if err != nil {
		return fmt.Errorf("failed to delete round: %w", err)
	}

	_, err = tx.Exec(
		`UPDATE tabs SET total = total - ? WHERE id = ?`,
		subTotal, tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to update tab total: %w", err)
	}

	return tx.Commit()
}

func CloseRound(db *sql.DB, roundId int, paymentMethod string) error {
	now := time.Now()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.Exec(
		`UPDATE rounds SET status = 'paid', closed_at = ?, payment_method = ?
		WHERE id = ? AND status = 'active'`,
		now, paymentMethod,
		roundId,
	)
	if err != nil {
		return fmt.Errorf("failed to close round %d: %w", roundId, err)
	}

	if err := checkRowsAffected(result, "round", roundId); err != nil {
		return err
	}

	var subTotal int
	var tabId int
	err = tx.QueryRow(
		"SELECT sub_total, tab_id FROM rounds WHERE id = ?",
		roundId,
	).Scan(&subTotal, &tabId)
	if err != nil {
		return fmt.Errorf("failed to fetch round subtotal: %w", err)
	}

	_, err = tx.Exec(
		"UPDATE tabs SET total = total - ? WHERE id = ?",
		subTotal, tabId,
	)
	if err != nil {
		return fmt.Errorf("failed to update tab total: %w", err)
	}

	return tx.Commit()
}

func UpdateRoundItem(db *sql.DB, roundId, itemId, newQty int) error {
	if newQty <= 0 {
		return DeleteRoundItem(db, roundId, itemId)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var oldLineTotal, price int
	err = tx.QueryRow(
		`SELECT line_total, price FROM round_items WHERE id = ? AND round_id = ?`,
		itemId, roundId,
	).Scan(&oldLineTotal, &price)
	if err == sql.ErrNoRows {
		return fmt.Errorf("item %d not found in round %d", itemId, roundId)
	}
	if err != nil {
		return fmt.Errorf("failed to fetch round item: %w", err)
	}

	newLineTotal := price * newQty
	delta := newLineTotal - oldLineTotal

	if _, err = tx.Exec(
		`UPDATE round_items
		SET quantity = ?, line_total = ?
		WHERE id = ?`,
		newQty, newLineTotal,
		itemId,
	); err != nil {
		return fmt.Errorf("failed to update round item: %w", err)
	}

	var tabId int
	if err = tx.QueryRow(`SELECT tab_id FROM rounds WHERE id = ?`, roundId).Scan(&tabId); err != nil {
		return fmt.Errorf("failed to fetch tab id: %w", err)
	}

	if _, err = tx.Exec(`UPDATE rounds SET sub_total = sub_total + ? WHERE id = ?`, delta, roundId); err != nil {
		return fmt.Errorf("failed to update round sub_total: %w", err)
	}
	if _, err = tx.Exec(`UPDATE tabs SET total = total + ? WHERE id = ?`, delta, tabId); err != nil {
		return fmt.Errorf("failed to update tab total: %w", err)
	}

	return tx.Commit()
}

func DeleteRoundItem(db *sql.DB, roundId, itemId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var lineTotal, tabId int
	err = tx.QueryRow(
		`SELECT ri.line_total, r.tab_id
		FROM round_items ri
		JOIN rounds r ON r.id = ri.round_id
		WHERE ri.id = ? AND ri.round_id = ?`,
		itemId, roundId,
	).Scan(&lineTotal, &tabId)
	if err == sql.ErrNoRows {
		return fmt.Errorf("item %d not found in round %d", itemId, roundId)
	}
	if err != nil {
		return fmt.Errorf("failed to fetch round item: %w", err)
	}

	if _, err = tx.Exec(`DELETE FROM round_item_addons WHERE round_item_id = ?`, itemId); err != nil {
		return fmt.Errorf("failed to delete round item addons: %w", err)
	}
	if _, err = tx.Exec(`DELETE FROM round_items WHERE id = ? AND round_id = ?`, itemId, roundId); err != nil {
		return fmt.Errorf("failed to delete round item: %w", err)
	}

	if _, err = tx.Exec(`UPDATE rounds SET sub_total = sub_total - ? WHERE id = ?`, lineTotal, roundId); err != nil {
		return fmt.Errorf("failed to update round sub_total: %w", err)
	}
	if _, err = tx.Exec(`UPDATE tabs SET total = total - ? WHERE id = ?`, lineTotal, tabId); err != nil {
		return fmt.Errorf("failed to update tab total: %w", err)
	}

	var remaining int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM round_items WHERE round_id = ?`, roundId).Scan(&remaining); err != nil {
		return fmt.Errorf("failed to count remaining items: %w", err)
	}
	if remaining == 0 {
		if _, err = tx.Exec(`DELETE FROM rounds WHERE id = ?`, roundId); err != nil {
			return fmt.Errorf("failed to remove empty round: %w", err)
		}
	}

	return tx.Commit()
}

// Used to capture round state before closing for receipt printing.
func GetRoundForPrint(db *sql.DB, roundId int) (models.Round, string, error) {
	var r models.Round
	var tabDisplayId string

	err := db.QueryRow(
		`SELECT r.id, r.tab_id, r.round_num, r.waiter_id, r.status, r.created_at, r.sub_total,
		        t.display_id
		FROM rounds r
		JOIN tabs t ON t.id = r.tab_id
		WHERE r.id = ?`,
		roundId,
	).Scan(
		&r.Id, &r.TabId, &r.RoundNum, &r.WaiterId, &r.Status, &r.CreatedAt,
		&r.SubTotal, &tabDisplayId,
	)
	if err == sql.ErrNoRows {
		return models.Round{}, "", fmt.Errorf("round %d not found", roundId)
	}
	if err != nil {
		return models.Round{}, "", fmt.Errorf("failed to fetch round: %w", err)
	}

	rows, err := db.Query(
		`SELECT id, item_id, item_name, variant_id, variant_name, price, quantity, line_total
		FROM round_items WHERE round_id = ?`,
		roundId,
	)
	if err != nil {
		return models.Round{}, "", fmt.Errorf("failed to fetch round items: %w", err)
	}
	defer rows.Close()

	r.Items = []models.RoundItem{}
	for rows.Next() {
		var item models.RoundItem
		var variantId sql.NullInt64
		item.RoundId = r.Id
		if err := rows.Scan(
			&item.Id, &item.ItemId, &item.ItemName,
			&variantId, &item.VariantName,
			&item.Price, &item.Quantity, &item.LineTotal,
		); err != nil {
			return models.Round{}, "", fmt.Errorf("failed to scan round item: %w", err)
		}

		item.VariantId = scanNullInt(variantId)
		r.Items = append(r.Items, item)
	}

	return r, tabDisplayId, rows.Err()
}
