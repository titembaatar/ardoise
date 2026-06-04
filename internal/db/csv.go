package db

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
)

func ExportItems(db *sql.DB, w io.Writer) error {
	items, err := GetItems(db, nil, nil, true)
	if err != nil {
		return fmt.Errorf("failed to fetch items: %w", err)
	}

	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"name", "category", "subcategory", "price"}); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	for _, item := range items {
		subCatName := ""
		if item.SubCatName != "" {
			subCatName = item.SubCatName
		}

		if err := cw.Write([]string{
			item.Name,
			item.CategoryName,
			subCatName,
			strconv.Itoa(item.Price),
		}); err != nil {
			return fmt.Errorf("failed to write item %s: %w", item.Name, err)
		}
	}

	cw.Flush()

	return cw.Error()
}

func ImportItems(db *sql.DB, r io.Reader) (imported, skipped, warned int, err error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1

	first, err := cr.Read()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to read csv: %w", err)
	}

	records, err := cr.ReadAll()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to read csv: %w", err)
	}

	if strings.ToLower(strings.TrimSpace(first[0])) != "name" {
		records = append([][]string{first}, records...)
	}

	catCache := map[string]int{}
	subCatCache := map[string]int{}

	getCatId := func(name string) (int, error) {
		if id, ok := catCache[name]; ok {
			return id, nil
		}

		var id int
		err := db.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(&id)
		if err == sql.ErrNoRows {
			result, err := db.Exec("INSERT INTO categories (name) VALUES (?)", name)
			if err != nil {
				return 0, fmt.Errorf("failed to create category %q: %w", name, err)
			}

			lid, _ := result.LastInsertId()
			id = int(lid)
			slog.Info("csv import: created category", "name", name)
		} else if err != nil {
			return 0, fmt.Errorf("failed to lookup category %q: %w", name, err)
		}

		catCache[name] = id

		return id, nil
	}

	getSubCatId := func(catId int, name string) (int, error) {
		if name == "" {
			return 0, nil
		}

		key := fmt.Sprintf("%d:%s", catId, name)
		if id, ok := subCatCache[key]; ok {
			return id, nil
		}

		var id int
		err := db.QueryRow(
			"SELECT id FROM sub_categories WHERE category_id = ? AND name = ?",
			catId, name,
		).Scan(&id)
		if err == sql.ErrNoRows {
			result, err := db.Exec(
				"INSERT INTO sub_categories (category_id, name) VALUES (?, ?)",
				catId, name,
			)
			if err != nil {
				return 0, fmt.Errorf("failed to create subcategory %q: %w", name, err)
			}

			lid, _ := result.LastInsertId()
			id = int(lid)
			slog.Info("csv import: created subcategory", "name", name)
		} else if err != nil {
			return 0, fmt.Errorf("failed to lookup subcategory %q: %w", name, err)
		}

		subCatCache[key] = id

		return id, nil
	}

	for i, record := range records {
		lineNum := i + 2

		if len(record) == 0 || (len(record) == 1 && strings.TrimSpace(record[0]) == "") {
			skipped++
			continue
		}

		if len(record) < 4 {
			return imported, skipped, warned, fmt.Errorf("line %d: expected 4 columns, got %d", lineNum, len(record))
		}

		name := strings.TrimSpace(record[0])
		catName := strings.TrimSpace(record[1])
		subCatName := strings.TrimSpace(record[2])
		priceStr := strings.TrimSpace(record[3])

		if name == "" || catName == "" {
			slog.Warn("csv import: skipping row with empty name or category", "line", lineNum)
			skipped++
			continue
		}

		price, err := strconv.Atoi(priceStr)
		if err != nil || price <= 0 {
			return imported, skipped, warned, fmt.Errorf("line %d: invalid price %q", lineNum, priceStr)
		}

		catId, err := getCatId(catName)
		if err != nil {
			return imported, skipped, warned, err
		}

		subCatId, err := getSubCatId(catId, subCatName)
		if err != nil {
			return imported, skipped, warned, err
		}

		var existingId, existingPrice int
		var existingSubCatId sql.NullInt64
		lookupErr := db.QueryRow(
			"SELECT id, price, sub_cat_id FROM items WHERE name = ? AND category_id = ?",
			name, catId,
		).Scan(&existingId, &existingPrice, &existingSubCatId)
		if lookupErr == nil {
			existingSub := int(existingSubCatId.Int64)
			if existingSub == subCatId {
				if existingPrice == price {
					skipped++
					continue
				}

				slog.Warn("csv import: item exists with different price, skipping",
					"name", name,
					"existing_price", existingPrice,
					"csv_price", price,
				)
				warned++
				continue
			}
		} else if lookupErr != sql.ErrNoRows {
			return imported, skipped, warned, fmt.Errorf("line %d: lookup failed: %w", lineNum, lookupErr)
		}

		var subCatPtr *int
		if subCatId != 0 {
			subCatPtr = &subCatId
		}

		_, err = db.Exec(
			"INSERT INTO items (name, category_id, sub_cat_id, price, available) VALUES (?, ?, ?, ?, 1)",
			name, catId, subCatPtr, price,
		)
		if err != nil {
			return imported, skipped, warned, fmt.Errorf("line %d: failed to insert item: %w", lineNum, err)
		}

		imported++
	}

	return imported, skipped, warned, nil
}
