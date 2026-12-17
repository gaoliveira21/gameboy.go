package cpu

import (
	"fmt"

	"github.com/gaoliveira21/gameboy.go/pkg/memory"
)

type instruction struct {
	operation func() uint
	Mnemonic  string
	Size      uint16
}

type GBZ80 struct {
	// Registers
	a, b, c, d, e, h, l uint8
	flags               *Flags

	sp, pc uint16

	cycles uint

	InterruptMasterEnabled bool
	Halt                   bool
	IsStopped              bool

	mem            memory.MemReadWriter
	instructionSet [256]*instruction
	prefixedSet    [256]*instruction
}

func NewGBZ80(m memory.MemReadWriter) *GBZ80 {
	g := &GBZ80{
		a: 0x01,
		b: 0x00,
		c: 0x13,
		d: 0x00,
		e: 0xd8,
		h: 0x01,
		l: 0x4d,
		flags: &Flags{
			value: 0xb0,
		},
		pc:  0x100,
		sp:  0xFFFE,
		mem: m,
	}

	g.initInstructionSet()
	g.initPrefixedSet()
	g.boot()

	return g
}

func (gbz *GBZ80) Run(debug bool) uint {
	opcode := gbz.fetch()
	instr := gbz.decode(opcode)
	cycles := gbz.exec(instr)

	if debug {
		fmt.Printf("[0x%X] %s\n", opcode, instr.Mnemonic)
		fmt.Printf("	[PC] = 0x%X\n", gbz.pc)
		fmt.Printf("	[SP] = 0x%X\n", gbz.sp)
		fmt.Printf("	[Flags] = 0x%X\n", gbz.flags.Value())
		fmt.Printf("	[A] = 0x%X [B] = 0x%X [C] = 0x%X [D] = 0x%X [E] = 0x%X  [H] = 0x%X [L] = 0x%X\n", gbz.a, gbz.b, gbz.c, gbz.d, gbz.e, gbz.h, gbz.l)
	}

	gbz.cycles += cycles

	return cycles
}

func (gbz *GBZ80) fetch() byte {
	opcode := gbz.mem.Read(gbz.pc)
	gbz.pc++
	return opcode
}

func (gbz *GBZ80) decode(opcode byte) *instruction {
	return gbz.instructionSet[opcode]
}

func (gbz *GBZ80) exec(instr *instruction) uint {
	return instr.operation()
}

func (gbz *GBZ80) boot() {
	gbz.mem.Write(0xFF00, 0xCF)
	gbz.mem.Write(0xFF01, 0x00)
	gbz.mem.Write(0xFF02, 0x7E)
	gbz.mem.Write(0xFF04, 0xAB)
	gbz.mem.Write(0xFF05, 0x00)
	gbz.mem.Write(0xFF06, 0x00)
	gbz.mem.Write(0xFF07, 0xF8)
	gbz.mem.Write(0xFF0F, 0xE1)
	gbz.mem.Write(0xFF10, 0x80)
	gbz.mem.Write(0xFF11, 0xBF)
	gbz.mem.Write(0xFF12, 0xF3)
	gbz.mem.Write(0xFF13, 0xFF)
	gbz.mem.Write(0xFF14, 0xBF)
	gbz.mem.Write(0xFF16, 0x3F)
	gbz.mem.Write(0xFF17, 0x00)
	gbz.mem.Write(0xFF18, 0xFF)
	gbz.mem.Write(0xFF19, 0xBF)
	gbz.mem.Write(0xFF1A, 0x7F)
	gbz.mem.Write(0xFF1B, 0xFF)
	gbz.mem.Write(0xFF1C, 0x9F)
	gbz.mem.Write(0xFF1D, 0xFF)
	gbz.mem.Write(0xFF1E, 0xBF)
	gbz.mem.Write(0xFF20, 0xFF)
	gbz.mem.Write(0xFF21, 0x00)
	gbz.mem.Write(0xFF22, 0x00)
	gbz.mem.Write(0xFF23, 0xBF)
	gbz.mem.Write(0xFF24, 0x77)
	gbz.mem.Write(0xFF25, 0xF3)
	gbz.mem.Write(0xFF26, 0xF1)
	gbz.mem.Write(0xFF40, 0x91)
	gbz.mem.Write(0xFF41, 0x85)
	gbz.mem.Write(0xFF42, 0x00)
	gbz.mem.Write(0xFF43, 0x00)
	gbz.mem.Write(0xFF44, 0x00)
	gbz.mem.Write(0xFF45, 0x00)
	gbz.mem.Write(0xFF46, 0xFF)
	gbz.mem.Write(0xFF47, 0xFC)
	gbz.mem.Write(0xFF48, 0xFF)
	gbz.mem.Write(0xFF49, 0xFF)
	gbz.mem.Write(0xFF4A, 0x00)
	gbz.mem.Write(0xFF4B, 0x00)
	gbz.mem.Write(0xFFFF, 0x00)
}
