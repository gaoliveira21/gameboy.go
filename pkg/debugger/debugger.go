package debugger

import (
	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Debugger struct {
	cartridge *cartridge.Cartridge
	app       *tview.Application
	output    *tview.TextView
}

func NewDebugger() *Debugger {
	output := tview.NewTextView().ScrollToEnd()
	output.SetBorder(true).SetTitle("Gameboy Emulator")

	d := &Debugger{
		app:    tview.NewApplication(),
		output: output,
	}

	d.app.SetRoot(output, true).SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyCtrlC {
			d.app.Stop()
			return nil
		}

		return event
	})

	return d
}

func (d *Debugger) AddCartridge(c *cartridge.Cartridge) *Debugger {
	d.cartridge = c
	return d
}

func (d *Debugger) Write(p []byte) (int, error) {
	buf := make([]byte, len(p))
	copy(buf, p)

	d.app.QueueUpdateDraw(func() {
		d.output.Write(buf)
	})

	return len(p), nil
}

func (d *Debugger) Print() {
	if err := d.app.Run(); err != nil {
		panic(err)
	}
}
