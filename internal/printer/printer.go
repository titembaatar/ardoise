package printer

import (
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"ardoise/internal/models"
	"golang.org/x/text/encoding/charmap"
)

// ESC/POS commands
var (
	cmdCodePage    = []byte{0x1B, 0x74, 0x02}
	cmdInit        = []byte{0x1B, 0x40}
	cmdAlignLeft   = []byte{0x1B, 0x61, 0x00}
	cmdAlignCenter = []byte{0x1B, 0x61, 0x01}
	cmdAlignRight  = []byte{0x1B, 0x61, 0x02}
	cmdBoldOn      = []byte{0x1B, 0x45, 0x01}
	cmdBoldOff     = []byte{0x1B, 0x45, 0x00}
	cmdCut         = []byte{0x1D, 0x56, 0x42, 0x00}
	cmdFeed        = []byte{0x0A}

	cmdSizeNormal = []byte{0x1D, 0x21, 0x00}
	cmdSizeDouble = []byte{0x1D, 0x21, 0x11}
)

type printerConfig struct {
	address    string
	width      int
	roundScale int // 1 = normal, 2 = double
	blankLines int
}

type Printer struct {
	barName string
	cfg     atomic.Pointer[printerConfig]
}

type printBuf struct {
	buf []byte
}

type groupedItem struct {
	label    string
	quantity int
	price    int // unit price in cents
}

func (b *printBuf) write(data []byte) {
	b.buf = append(b.buf, data...)
}

func (b *printBuf) print(s string) {
	b.buf = fmt.Appendf(b.buf, "%s\n", s)
}

func (b *printBuf) printf(format string, args ...any) {
	b.buf = fmt.Appendf(b.buf, format+"\n", args...)
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "..."
}

func toCP850(s string) string {
	s = strings.NewReplacer(
		"\u2018", "'", // left single quotation mark '
		"\u2019", "'", // right single quotation mark '
		"\u201C", "\"", // left double quotation mark "
		"\u201D", "\"", // right double quotation mark "
	).Replace(s)
	encoder := charmap.CodePage850.NewEncoder()
	encoded, err := encoder.String(s)
	if err != nil {
		return s
	}
	return encoded
}

func itemLine(label, price string, width int) string {
	priceWidth := 8
	nameWidth := width - priceWidth
	label = truncate(label, nameWidth)
	return fmt.Sprintf("%-*s%*s", nameWidth, label, priceWidth, price)
}

func concatenateTabItems(tab models.Tab) []groupedItem {
	type key struct {
		itemId int
		price  int
	}
	type agg struct {
		itemName    string
		variantName string
		sameVariant bool
		quantity    int
	}

	groups := make(map[key]*agg)
	order := []key{}

	for _, round := range tab.Rounds {
		if round.Status != "active" {
			continue
		}
		for _, item := range round.Items {
			k := key{item.ItemId, item.Price}
			if g, exists := groups[k]; exists {
				g.quantity += item.Quantity
				if g.variantName != item.VariantName {
					g.sameVariant = false
				}
			} else {
				groups[k] = &agg{
					itemName:    item.ItemName,
					variantName: item.VariantName,
					sameVariant: true,
					quantity:    item.Quantity,
				}
				order = append(order, k)
			}
		}
	}

	result := make([]groupedItem, 0, len(order))
	for _, k := range order {
		g := groups[k]
		label := g.itemName
		if g.sameVariant && g.variantName != "" {
			label += " " + g.variantName
		}
		result = append(result, groupedItem{
			label:    label,
			quantity: g.quantity,
			price:    k.price,
		})
	}
	return result
}

func New(ip, port, barName string, width, roundScale, blankLines int) *Printer {
	p := &Printer{barName: barName}
	p.UpdateConfig(ip, port, width, roundScale, blankLines)
	return p
}

func (p *Printer) UpdateConfig(ip, port string, width, roundScale, blankLines int) {
	p.cfg.Store(&printerConfig{
		address:    net.JoinHostPort(ip, port),
		width:      width,
		roundScale: roundScale,
		blankLines: blankLines,
	})
}

func (p *Printer) initPrint(b *printBuf) {
	b.write(cmdInit)
	b.write(cmdCodePage)
	b.write(cmdSizeNormal)
}

func (p *Printer) printBlankSpacer(b *printBuf) {
	cfg := p.cfg.Load()
	for range cfg.blankLines {
		b.write(cmdFeed)
	}
}

func (p *Printer) printHeader(b *printBuf) {
	b.print(toCP850(p.barName))
}

func (p *Printer) printSeparator(b *printBuf, width int) {
	b.print(strings.Repeat("-", width))
}

func (p *Printer) printRoundInfo(b *printBuf, round models.Round, waiterName string) {
	b.print(toCP850(fmt.Sprintf("Tournée #%d", round.RoundNum)))
	b.printf("Serveur: %s", toCP850(waiterName))
	b.printf("Heure:   %s", round.CreatedAt.Format("15:04"))
}

func (p *Printer) printPaymentMethod(b *printBuf, method string) {
	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	switch method {
	case "card":
		b.print(toCP850("PAYÉ PAR CB"))
	case "cash":
		b.print(toCP850("PAYÉ EN ESPÈCES"))
	}
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
}

func (p *Printer) cutPrint(b *printBuf) {
	b.write(cmdFeed)
	b.write(cmdCut)
}

func (p *Printer) PrintRound(round models.Round, tabName string, waiterName string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	p.printBlankSpacer(b)

	if cfg.roundScale == 2 {
		b.write(cmdSizeDouble)
	}
	w := cfg.width / cfg.roundScale

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.print(toCP850(tabName))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)

	p.printRoundInfo(b, round, waiterName)
	p.printSeparator(b, w)

	for i, item := range round.Items {
		if i > 0 {
			b.write(cmdFeed)
		}

		name := item.ItemName
		if item.VariantName != "" {
			name += " " + item.VariantName
		}

		b.print(fmt.Sprintf("%dx %s", item.Quantity, toCP850(name)))

		for _, addon := range item.Addons {
			b.printf("  + %dx %s", addon.Quantity, toCP850(addon.AddonName))
		}

		if item.Note != "" {
			b.print(toCP850(fmt.Sprintf("  * %s", item.Note)))
		}
	}

	p.printSeparator(b, w)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
	b.print(itemLine("TOTAL", total, w))
	b.write(cmdBoldOff)

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintRoundPaid(round models.Round, tabDisplayId string, waiterName string, paymentMethod string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.print(toCP850(tabDisplayId))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)

	p.printRoundInfo(b, round, waiterName)
	p.printSeparator(b, cfg.width)

	for _, item := range round.Items {
		name := item.ItemName
		if item.VariantName != "" {
			name += " " + item.VariantName
		}
		label := fmt.Sprintf("%dx %s", item.Quantity, toCP850(name))
		price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)
		b.print(itemLine(label, price, cfg.width))
	}

	p.printSeparator(b, cfg.width)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
	b.print(itemLine("TOTAL", total, cfg.width))
	b.write(cmdBoldOff)
	p.printSeparator(b, cfg.width)

	p.printPaymentMethod(b, paymentMethod)

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintTabPaid(tab models.Tab, waiterName string, paymentMethod string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.print(toCP850(tab.DisplayId))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)
	b.printf("Serveur : %s", toCP850(waiterName))
	p.printSeparator(b, cfg.width)

	items := concatenateTabItems(tab)
	var grandTotal int
	for _, item := range items {
		lineTotal := item.quantity * item.price
		grandTotal += lineTotal
		label := fmt.Sprintf("%dx %s", item.quantity, toCP850(item.label))
		price := fmt.Sprintf("%d.%02d", lineTotal/100, lineTotal%100)
		b.print(itemLine(label, price, cfg.width))
	}

	p.printSeparator(b, cfg.width)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.print(itemLine("TOTAL", total, cfg.width))
	b.write(cmdBoldOff)

	p.printSeparator(b, cfg.width)
	p.printPaymentMethod(b, paymentMethod)

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintTabCustomer(tab models.Tab, waiterName string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.print(toCP850(tab.DisplayId))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)
	b.printf("Serveur : %s", toCP850(waiterName))
	p.printSeparator(b, cfg.width)

	items := concatenateTabItems(tab)
	var grandTotal int
	for _, item := range items {
		lineTotal := item.quantity * item.price
		grandTotal += lineTotal
		label := fmt.Sprintf("%dx %s", item.quantity, toCP850(item.label))
		price := fmt.Sprintf("%d.%02d", lineTotal/100, lineTotal%100)
		b.print(itemLine(label, price, cfg.width))
	}

	p.printSeparator(b, cfg.width)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.print(itemLine("TOTAL", total, cfg.width))
	b.write(cmdBoldOff)

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintTabDetails(tab models.Tab, waiterName string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.print(toCP850(tab.DisplayId))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)
	b.printf("Serveur : %s", toCP850(waiterName))
	p.printSeparator(b, cfg.width)

	var grandTotal int
	for _, round := range tab.Rounds {
		if round.Status != "active" {
			continue
		}

		b.print(toCP850(fmt.Sprintf("Tournée #%d · %s", round.RoundNum, round.CreatedAt.Format("15:04"))))
		for _, item := range round.Items {
			name := item.ItemName
			if item.VariantName != "" {
				name += " " + item.VariantName
			}

			label := fmt.Sprintf("  %dx %s", item.Quantity, toCP850(name))
			price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)
			b.print(itemLine(label, price, cfg.width))
		}

		b.write(cmdFeed)
		subtotal := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
		b.print(itemLine("  Sous-total", subtotal, cfg.width))
		p.printSeparator(b, cfg.width)
		grandTotal += round.SubTotal
	}

	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.print(itemLine("TOTAL", total, cfg.width))
	b.write(cmdBoldOff)

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintStats(stats models.PeriodStats, periodLabel string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.write(cmdBoldOff)
	b.print(toCP850(periodLabel))
	b.write(cmdAlignLeft)
	p.printSeparator(b, cfg.width)

	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", stats.TotalRevenue/100, stats.TotalRevenue%100)
	b.print(itemLine("CA", total, cfg.width))
	b.write(cmdBoldOff)
	if stats.CashRevenue > 0 {
		b.print(itemLine(toCP850("  Espèces"), fmt.Sprintf("%d.%02d", stats.CashRevenue/100, stats.CashRevenue%100), cfg.width))
	}
	if stats.CardRevenue > 0 {
		b.print(itemLine(toCP850("  Carte"), fmt.Sprintf("%d.%02d", stats.CardRevenue/100, stats.CardRevenue%100), cfg.width))
	}
	if stats.UnknownRevenue > 0 {
		b.print(itemLine(toCP850("  Non défini"), fmt.Sprintf("%d.%02d", stats.UnknownRevenue/100, stats.UnknownRevenue%100), cfg.width))
	}
	p.printSeparator(b, cfg.width)

	if len(stats.TopByQty) > 0 {
		b.print(toCP850("TOP 3 QUANTITÉ"))
		for i, s := range stats.TopByQty {
			label := fmt.Sprintf("%d. %s", i+1, toCP850(truncate(s.Name, cfg.width-12)))
			b.print(itemLine(label, fmt.Sprintf("%dx", s.Quantity), cfg.width))
		}

		p.printSeparator(b, cfg.width)
	}

	if len(stats.TopByRevenue) > 0 {
		b.print(toCP850("TOP 3 CA"))
		for i, s := range stats.TopByRevenue {
			label := fmt.Sprintf("%d. %s", i+1, toCP850(truncate(s.Name, cfg.width-12)))
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.print(itemLine(label, price, cfg.width))
		}

		p.printSeparator(b, cfg.width)
	}

	if len(stats.ByCategory) > 0 {
		b.print(toCP850("PAR CATÉGORIE"))
		for _, s := range stats.ByCategory {
			label := toCP850(truncate(s.Name, cfg.width-10))
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.print(itemLine(label, price, cfg.width))
		}

		p.printSeparator(b, cfg.width)
	}

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintDetailStats(stats models.PeriodStats, periodLabel string) error {
	cfg := p.cfg.Load()
	conn, err := net.DialTimeout("tcp", cfg.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	b.write(cmdFeed)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.write(cmdBoldOff)
	b.print(toCP850(periodLabel))
	b.printf("%s -> %s", stats.From.Format("02/01"), stats.To.Format("02/01"))
	b.write(cmdAlignLeft)
	p.printSeparator(b, cfg.width)

	b.print(toCP850("RÉSUMÉ"))
	var avgPerTab int
	if stats.TabCount > 0 {
		avgPerTab = stats.TotalRevenue / stats.TabCount
	}
	b.print(itemLine(toCP850("CA total"), fmt.Sprintf("%d.%02d", stats.TotalRevenue/100, stats.TotalRevenue%100), cfg.width))
	if stats.CashRevenue > 0 {
		b.print(itemLine(toCP850("  Espèces"), fmt.Sprintf("%d.%02d", stats.CashRevenue/100, stats.CashRevenue%100), cfg.width))
	}
	if stats.CardRevenue > 0 {
		b.print(itemLine(toCP850("  Carte"), fmt.Sprintf("%d.%02d", stats.CardRevenue/100, stats.CardRevenue%100), cfg.width))
	}
	if stats.UnknownRevenue > 0 {
		b.print(itemLine(toCP850("  Non défini"), fmt.Sprintf("%d.%02d", stats.UnknownRevenue/100, stats.UnknownRevenue%100), cfg.width))
	}
	b.print(itemLine(toCP850("Ardoises"), fmt.Sprintf("%d", stats.TabCount), cfg.width))
	b.print(itemLine(toCP850("Articles vendus"), fmt.Sprintf("%d", stats.ItemsSold), cfg.width))
	b.print(itemLine(toCP850("Moy/Ardoise"), fmt.Sprintf("%d.%02d", avgPerTab/100, avgPerTab%100), cfg.width))
	p.printSeparator(b, cfg.width)

	if len(stats.ByCategory) > 0 {
		b.print(toCP850("PAR CATÉGORIE"))
		for _, s := range stats.ByCategory {
			var pct int
			if stats.TotalRevenue > 0 {
				pct = s.Revenue * 100 / stats.TotalRevenue
			}

			label := fmt.Sprintf("%s (%d%%)", toCP850(truncate(s.Name, cfg.width-18)), pct)
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.print(itemLine(label, price, cfg.width))
		}

		p.printSeparator(b, cfg.width)
	}

	p.cutPrint(b)

	_, err = conn.Write(b.buf)
	return err
}
