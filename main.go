package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gaoliveira21/gameboy.go/pkg/cpu"
	"github.com/gaoliveira21/gameboy.go/pkg/memory"
	"github.com/gaoliveira21/gameboy.go/pkg/timer"
)

// const maxCycles = 69905

func Run(c *cartridge.Cartridge) {
	memory := memory.NewMemory(c)
	cpu := cpu.NewGBZ80(memory)
	timer := timer.NewTimer(memory)
	var cycles uint = 0

	var msg strings.Builder

	for {
		cycles += cpu.Run(false)
		timer.Update(cycles)

		if memory.Read(0xFF02) == 0x81 {
			c := memory.Read(0xFF01)
			msg.WriteByte(c)
			memory.Write(0xFF02, 0x0)
		}

		if msg.Len() > 0 {
			fmt.Println(msg.String())
		}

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
