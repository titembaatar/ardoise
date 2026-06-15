package printer

import (
	"fmt"
	"net"
	"strings"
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

type Printer struct {
	address    string
	barName    string
	width      int
	roundScale int // 1 = normal, 2 = double
	blankLines int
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

func (b *printBuf) writeln(s string) {
	b.buf = fmt.Appendf(b.buf, "%s\n", s)
}

func (b *printBuf) writefln(format string, args ...any) {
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

func itemLineN(label, price string, width int) string {
	priceWidth := 8
	nameWidth := width - priceWidth
	return fmt.Sprintf("%-*s%*s", nameWidth, label, priceWidth, price)
}

func (p *Printer) itemLine(label, price string) string {
	return itemLineN(label, price, p.width)
}

func groupTabItems(tab models.Tab) []groupedItem {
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
	return &Printer{
		address:    net.JoinHostPort(ip, port),
		barName:    barName,
		width:      width,
		roundScale: roundScale,
		blankLines: blankLines,
	}
}

func (p *Printer) initPrint(b *printBuf) {
	b.write(cmdInit)
	b.write(cmdCodePage)
	b.write(cmdSizeNormal)
}

func (p *Printer) printBlankSpacer(b *printBuf) {
	for range p.blankLines {
		b.write(cmdFeed)
	}
}

func (p *Printer) printHeader(b *printBuf) {
	b.writeln(toCP850(p.barName))
}

func (p *Printer) printSeparator(b *printBuf, width int) {
	b.writeln(strings.Repeat("-", width))
}

func (p *Printer) printRoundInfo(b *printBuf, round models.Round, waiterName string) {
	b.writeln(toCP850(fmt.Sprintf("Tournée #%d", round.RoundNum)))
	b.writefln("Serveur: %s", toCP850(waiterName))
	b.writefln("Heure:   %s", round.CreatedAt.Format("15:04"))
}

func (p *Printer) printRoundItem(b *printBuf, item models.RoundItem, width int) {
	name := item.ItemName
	if item.VariantName != "" {
		name += " " + item.VariantName
	}

	label := fmt.Sprintf("%dx %s", item.Quantity, toCP850(name))
	price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)
	b.writeln(itemLineN(label, price, width))

	for _, addon := range item.Addons {
		b.writeln(fmt.Sprintf("  + %dx %s", addon.Quantity, toCP850(addon.AddonName)))
	}

	if item.Note != "" {
		b.writeln(toCP850(fmt.Sprintf("  * %s", item.Note)))
	}
}

func (p *Printer) PrintRound(round models.Round, tabName string, waiterName string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	p.printBlankSpacer(b)

	if p.roundScale == 2 {
		b.write(cmdSizeDouble)
	}
	w := p.width / p.roundScale

	// Header
	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.writeln(toCP850(tabName))
	b.write(cmdBoldOff)
	b.write(cmdAlignLeft)
	b.write(cmdFeed)

	// Round info + items
	p.printRoundInfo(b, round, waiterName)
	p.printSeparator(b, w)
	for _, item := range round.Items {
		p.printRoundItem(b, item, w)
	}

	// Total
	p.printSeparator(b, w)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
	b.writeln(itemLineN("TOTAL", total, w))
	b.write(cmdBoldOff)

	b.write(cmdSizeNormal)
	p.printBlankSpacer(b)
	b.write(cmdCut)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintTab(tab models.Tab, waiterName string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.write(cmdBoldOff)
	b.writeln(toCP850(tab.DisplayId))
	b.write(cmdAlignLeft)
	b.writefln("Serveur : %s", toCP850(waiterName))
	p.printSeparator(b, p.width)

	items := groupTabItems(tab)
	var grandTotal int
	for _, item := range items {
		lineTotal := item.quantity * item.price
		grandTotal += lineTotal
		label := fmt.Sprintf("%dx %s", item.quantity, toCP850(item.label))
		price := fmt.Sprintf("%d.%02d", lineTotal/100, lineTotal%100)
		b.writeln(p.itemLine(label, price))
	}

	p.printSeparator(b, p.width)
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.writeln(p.itemLine("TOTAL", total))
	b.write(cmdBoldOff)

	p.printBlankSpacer(b)
	b.write(cmdCut)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintDetailTab(tab models.Tab, waiterName string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.write(cmdBoldOff)
	b.writeln(toCP850(tab.Name))
	b.writeln(toCP850(tab.DisplayId))
	b.write(cmdAlignLeft)
	b.writefln("Serveur : %s", toCP850(waiterName))
	p.printSeparator(b, p.width)

	var grandTotal int
	for _, round := range tab.Rounds {
		if round.Status != "active" {
			continue
		}
		b.writeln(toCP850(fmt.Sprintf("Tournée #%d · %s", round.RoundNum, round.CreatedAt.Format("15:04"))))
		for _, item := range round.Items {
			name := item.ItemName
			if item.VariantName != "" {
				name += " " + item.VariantName
			}
			label := fmt.Sprintf("  %dx %s", item.Quantity, toCP850(name))
			price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)
			b.writeln(p.itemLine(label, price))
		}
		b.writeln("")
		subtotal := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
		b.writeln(p.itemLine("  Sous-total", subtotal))
		p.printSeparator(b, p.width)
		grandTotal += round.SubTotal
	}

	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.writeln(p.itemLine("TOTAL", total))
	b.write(cmdBoldOff)

	p.printBlankSpacer(b)
	b.write(cmdCut)

	_, err = conn.Write(b.buf)
	return err
}

func (p *Printer) PrintStats(stats models.PeriodStats, periodLabel string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}
	p.initPrint(b)
	p.printBlankSpacer(b)

	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.printHeader(b)
	b.write(cmdBoldOff)
	b.writeln(toCP850(periodLabel))
	b.write(cmdAlignLeft)
	p.printSeparator(b, p.width)

	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", stats.TotalRevenue/100, stats.TotalRevenue%100)
	b.writeln(p.itemLine("TOTAL", total))
	b.write(cmdBoldOff)
	p.printSeparator(b, p.width)

	if len(stats.TopByQty) > 0 {
		b.writeln("TOP 3 QUANTITE")
		for i, s := range stats.TopByQty {
			label := fmt.Sprintf("%d. %s", i+1, truncate(s.Name, p.width-12))
			value := fmt.Sprintf("%dx", s.Quantity)
			b.writeln(p.itemLine(label, value))
		}
		p.printSeparator(b, p.width)
	}

	if len(stats.TopByRevenue) > 0 {
		b.writeln("TOP 3 CA")
		for i, s := range stats.TopByRevenue {
			label := fmt.Sprintf("%d. %s", i+1, truncate(s.Name, p.width-12))
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.writeln(p.itemLine(label, price))
		}
		p.printSeparator(b, p.width)
	}

	if len(stats.ByCategory) > 0 {
		b.writeln("PAR CATEGORIE")
		for _, s := range stats.ByCategory {
			label := truncate(s.Name, p.width-10)
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.writeln(p.itemLine(label, price))
		}
		p.printSeparator(b, p.width)
	}

	p.printBlankSpacer(b)
	b.write(cmdCut)

	_, err = conn.Write(b.buf)
	return err
}
