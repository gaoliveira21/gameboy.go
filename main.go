package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gaoliveira21/gameboy.go/pkg/cpu"
	"github.com/gaoliveira21/gameboy.go/pkg/memory"
)

// const maxCycles = 69905

func Run(c *cartridge.Cartridge) {
	memory := memory.NewMemory(c)
	cpu := cpu.NewGBZ80(memory)
	var cycles uint = 0

	for {
		cycles += cpu.Run(true)
		// timer.Update(cycles)
		// graphics.Update(cycles)
		// cpu.Interrupt()
	}

	// graphics.Render()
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
