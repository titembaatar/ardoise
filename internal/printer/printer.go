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
	cmdBoldOn      = []byte{0x1B, 0x45, 0x01}
	cmdBoldOff     = []byte{0x1B, 0x45, 0x00}
	cmdCut         = []byte{0x1D, 0x56, 0x42, 0x00}
	cmdFeed        = []byte{0x0A}

	cmdSizeNormal = []byte{0x1D, 0x21, 0x00}
	cmdSizeDouble = []byte{0x1D, 0x21, 0x11}
)

type Printer struct {
	address string
	barName string
	width   int
}

type printBuf struct {
	buf []byte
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

func (p *Printer) writeSized(b *printBuf, cmd []byte, multiplier int, fn func(width int)) {
	b.write(cmd)
	fn(p.width / multiplier)
	b.write(cmdSizeNormal)
}

func New(ip, port, barName string, width int) *Printer {
	return &Printer{
		address: net.JoinHostPort(ip, port),
		barName: barName,
		width:   width,
	}
}

func (p *Printer) printItem(b *printBuf, item models.RoundItem) {
	name := item.ItemName
	if item.VariantName != "" {
		name += " " + item.VariantName
	}
	price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)

	p.writeSized(b, cmdSizeDouble, 2, func(w int) {
		label := fmt.Sprintf("%dx %s", item.Quantity, toCP850(name))
		b.writeln(itemLineN(label, price, w))
	})

	for _, addon := range item.Addons {
		b.writeln(fmt.Sprintf("   + %dx %s", addon.Quantity, toCP850(addon.AddonName)))
	}

	if item.Note != "" {
		b.writeln(toCP850(fmt.Sprintf("   * %s", item.Note)))
	}
}

func (p *Printer) PrintRound(round models.Round, tabName string, waiterName string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	b := &printBuf{}

	// Init
	b.write(cmdInit)
	b.write(cmdCodePage)
	b.write(cmdSizeNormal)

	// Header
	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	p.writeSized(b, cmdSizeDouble, 2, func(w int) {
		b.writeln(toCP850(p.barName))
		b.writeln(toCP850(tabName))
	})
	b.write(cmdBoldOff)

	// Round info
	b.write(cmdAlignLeft)
	p.writeSized(b, cmdSizeDouble, 2, func(w int) {
		b.writeln(toCP850(fmt.Sprintf("Tournée #%d", round.RoundNum)))
		b.writefln("Serveur: %s", toCP850(waiterName))
		b.writefln("Heure:   %s", round.CreatedAt.Format("15:04"))
		b.writeln(strings.Repeat("-", w))
	})

	// Items
	for _, item := range round.Items {
		p.printItem(b, item)
	}

	// Separator
	p.writeSized(b, cmdSizeDouble, 2, func(w int) {
		b.writeln(strings.Repeat("-", w))
	})

	// Total
	b.write(cmdBoldOn)
	p.writeSized(b, cmdSizeDouble, 2, func(w int) {
		total := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
		b.writeln(itemLineN("TOTAL", total, w))
	})
	b.write(cmdBoldOff)

	for range 4 {
		b.write(cmdFeed)
	}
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

	b.write(cmdInit)
	b.write(cmdCodePage)

	// Header
	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	b.writeln(toCP850(p.barName))
	b.write(cmdBoldOff)
	b.writeln(toCP850(tab.Name))
	b.writeln(toCP850(tab.DisplayId))
	b.write(cmdAlignLeft)
	b.writefln("Serveur : %s", toCP850(waiterName))
	b.writeln(strings.Repeat("-", p.width))

	// Unpaid rounds only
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
		b.writeln(strings.Repeat("-", p.width))

		grandTotal += round.SubTotal
	}

	// Grand total
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", grandTotal/100, grandTotal%100)
	b.writeln(p.itemLine("TOTAL", total))
	b.write(cmdBoldOff)

	for range 4 {
		b.write(cmdFeed)
	}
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

	b.write(cmdInit)
	b.write(cmdCodePage)

	// Blank spaceer
	for range 4 {
		b.write(cmdFeed)
	}

	// Header
	b.write(cmdAlignCenter)
	b.write(cmdBoldOn)
	b.writeln(toCP850(p.barName))
	b.write(cmdBoldOff)
	b.writeln(toCP850(periodLabel))
	b.write(cmdAlignLeft)
	b.writeln(strings.Repeat("-", p.width))

	// Total revenue
	b.write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", stats.TotalRevenue/100, stats.TotalRevenue%100)
	b.writeln(p.itemLine("TOTAL", total))
	b.write(cmdBoldOff)
	b.writeln(strings.Repeat("-", p.width))

	// Top 3 by quantity
	if len(stats.TopByQty) > 0 {
		b.writeln("TOP 3 QUANTITE")
		for i, s := range stats.TopByQty {
			label := fmt.Sprintf("%d. %s", i+1, truncate(s.Name, p.width-12))
			value := fmt.Sprintf("%dx", s.Quantity)
			b.writeln(p.itemLine(label, value))
		}
		b.writeln(strings.Repeat("-", p.width))
	}

	// Top 3 by revenue
	if len(stats.TopByRevenue) > 0 {
		b.writeln("TOP 3 CA")
		for i, s := range stats.TopByRevenue {
			label := fmt.Sprintf("%d. %s", i+1, truncate(s.Name, p.width-12))
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.writeln(p.itemLine(label, price))
		}
		b.writeln(strings.Repeat("-", p.width))
	}

	// By category
	if len(stats.ByCategory) > 0 {
		b.writeln("PAR CATEGORIE")
		for _, s := range stats.ByCategory {
			label := truncate(s.Name, p.width-10)
			price := fmt.Sprintf("%d.%02d", s.Revenue/100, s.Revenue%100)
			b.writeln(p.itemLine(label, price))
		}
		b.writeln(strings.Repeat("-", p.width))
	}

	for range 4 {
		b.write(cmdFeed)
	}
	b.write(cmdCut)

	_, err = conn.Write(b.buf)
	return err
}
