package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gaoliveira21/gameboy.go/pkg/cpu"
	"github.com/gaoliveira21/gameboy.go/pkg/debugger"
	"github.com/gaoliveira21/gameboy.go/pkg/graphics"
	"github.com/gaoliveira21/gameboy.go/pkg/memory"
	"github.com/gaoliveira21/gameboy.go/pkg/timer"
)

const maxCycles = 69905

func Run(c *cartridge.Cartridge) {
	memory := memory.NewMemory(c)
	cpu := cpu.NewGBZ80(memory)
	var cycles uint = 0

	for cycles < maxCycles {
		PrintEmuInfo(c)

		cycles += cpu.Run(false)
		timer.Update(cycles)
		graphics.Update(cycles)
		// cpu.Interrupt()
	}

	graphics.Render()
}

func Debug(c *cartridge.Cartridge) {
	memory := memory.NewMemory(c)
	cpu := cpu.NewGBZ80(memory)
	buf := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		sentence, err := buf.ReadBytes('\n')
		if err != nil {
			os.Exit(1)
			return
		}

		if string(sentence) == "exit\n" {
			break
		}

		for range 50 {
			cpu.Run(true)
		}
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

	debugger.NewDebugger().AddCartridge(c).Start()

	// Run(c)
}
