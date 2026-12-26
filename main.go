package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gaoliveira21/gameboy.go/pkg/cpu"
	"github.com/gaoliveira21/gameboy.go/pkg/debugger"
	"github.com/gaoliveira21/gameboy.go/pkg/graphics"
	"github.com/gaoliveira21/gameboy.go/pkg/memory"
	"github.com/gaoliveira21/gameboy.go/pkg/timer"
	"github.com/veandco/go-sdl2/sdl"
)

const maxCycles = 69905
const FPS = 60

func Run(c *cartridge.Cartridge) {
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		panic(err)
	}
	defer sdl.Quit()

	memory := memory.NewMemory(c)
	cpu := cpu.NewGBZ80(memory)
	timer := timer.NewTimer(memory)
	ppu := graphics.NewPPU(memory)

	x, y := ppu.GetWindowPosition()
	d := debugger.NewDebugger(x+graphics.ScreenWidth+10, y).AddCartridge(c).AddPPU(ppu)

	ticker := time.NewTicker(time.Second / time.Duration(FPS))
	defer ticker.Stop()

	running := true
	for running {
		for {
			ev := sdl.PollEvent()
			if ev == nil {
				break
			}

			switch e := ev.(type) {
			case *sdl.QuitEvent:
				running = false
			case *sdl.KeyboardEvent:
				if e.GetType() == sdl.KEYDOWN && e.Keysym.Sym == sdl.K_ESCAPE {
					running = false
				}
			}
		}

		if !running {
			break
		}

		<-ticker.C

		var cycles uint = 0

		for cycles < maxCycles {
			instrCycles := cpu.Run(false)
			timer.Update(instrCycles)
			cycles += instrCycles

			if memory.Read(0xFF02) == 0x81 {
				c := memory.Read(0xFF01)
				fmt.Printf("%s", string(c))
				memory.Write(0xFF02, 0x0)
			}

			ppu.Update(cycles)
		}

		ppu.Render()
		d.Update()
	}
}

func PrintEmuInfo(c *cartridge.Cartridge) {
	c.PrintLogo(os.Stdout)
	os.Stdout.WriteString("ROM Loaded successfully!!\n")
	os.Stdout.WriteString("_______________________\n")
	fmt.Fprintf(os.Stdout, "[Title]=%s\n", c.Title())
	fmt.Fprintf(os.Stdout, "[MBC Type]=%02d\n", c.MbcType())
	fmt.Fprintf(os.Stdout, "[Size]=%d bytes\n", c.Length())
	fmt.Fprintf(os.Stdout, "[Checksum]=0x%2.2X bytes\n", c.Checksum())
}

func main() {
	rPath := flag.String("rom", "", "Path to ROM file")

	flag.Parse()

	c, err := cartridge.New(*rPath)
	if err != nil {
		panic(err)
	}

	PrintEmuInfo(c)

	Run(c)
}
