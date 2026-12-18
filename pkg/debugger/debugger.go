package debugger

import (
	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/rivo/tview"
)

type Debugger struct {
	cartridge *cartridge.Cartridge
}

func NewDebugger() *Debugger {
	return &Debugger{}
}

func (d *Debugger) AddCartridge(c *cartridge.Cartridge) *Debugger {
	d.cartridge = c
	return d
}

func (d *Debugger) Start() {
	box := tview.NewBox().SetBorder(true).SetTitle("Gameboy Emulator")

	if err := tview.NewApplication().SetRoot(box, true).Run(); err != nil {
		panic(err)
	}
}
