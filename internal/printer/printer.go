package printer

import (
	"fmt"
	"net"
	"strings"
	"time"

	"ardoise/internal/models"
)

// ESC/POS commands
var (
	cmdInit        = []byte{0x1B, 0x40}
	cmdAlignLeft   = []byte{0x1B, 0x61, 0x00}
	cmdAlignCenter = []byte{0x1B, 0x61, 0x01}
	cmdBoldOn      = []byte{0x1B, 0x45, 0x01}
	cmdBoldOff     = []byte{0x1B, 0x45, 0x00}
	cmdCut         = []byte{0x1D, 0x56, 0x42, 0x00}
	cmdFeed        = []byte{0x0A}
)

type Printer struct {
	address string
	barName string
}

func New(ip, port, barName string) *Printer {
	return &Printer{
		address: net.JoinHostPort(ip, port),
		barName: barName,
	}
}

func (p *Printer) PrintRound(round models.Round, tabName string, waiterName string) error {
	conn, err := net.DialTimeout("tcp", p.address, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to printer: %w", err)
	}
	defer conn.Close()

	var buf []byte

	write := func(b []byte) {
		buf = append(buf, b...)
	}
	writeln := func(s string) {
		buf = fmt.Appendf(buf, "%s\n", s)
	}
	writefln := func(format string, args ...any) {
		buf = fmt.Appendf(buf, format+"\n", args...)
	}

	// Init
	write(cmdInit)

	// Header
	write(cmdAlignCenter)
	write(cmdBoldOn)
	writeln(p.barName)
	write(cmdBoldOff)
	writeln(tabName)

	// Round info
	write(cmdAlignLeft)
	writefln("Tournée #%d", round.RoundNum)
	writefln("Serveur: %s", waiterName)
	writefln("Heure:   %s", round.CreatedAt.Format("15:04"))
	writeln(strings.Repeat("-", 32))

	// Items
	for _, item := range round.Items {
		label := fmt.Sprintf("%dx %s", item.Quantity, item.ItemName)
		price := fmt.Sprintf("%d.%02d", item.LineTotal/100, item.LineTotal%100)
		writefln("%-24s%5s", label, price)
	}

	writeln(strings.Repeat("-", 32))

	// Total
	write(cmdBoldOn)
	total := fmt.Sprintf("%d.%02d", round.SubTotal/100, round.SubTotal%100)
	writefln("%-24s%5s", "TOTAL", total)
	write(cmdBoldOff)

	for range 4 {
		write(cmdFeed)
	}
	write(cmdCut)

	_, err = conn.Write(buf)
	return err
}
