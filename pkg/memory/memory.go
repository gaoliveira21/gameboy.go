package memory

import (
	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
)

/* Memory Map
0000	3FFF	16 KiB ROM bank 00	From cartridge, usually a fixed bank
4000	7FFF	16 KiB ROM Bank 01–NN	From cartridge, switchable bank via mapper (if any)
8000	9FFF	8 KiB Video RAM (VRAM)	In CGB mode, switchable bank 0/1
A000	BFFF	8 KiB External RAM	From cartridge, switchable bank if any
C000	CFFF	4 KiB Work RAM (WRAM0)
D000	DFFF	4 KiB Work RAM (WRAMX)	In CGB mode, switchable bank 1–7
E000	FDFF	Echo RAM (mirror of C000–DDFF)	Nintendo says use of this area is prohibited.
FE00	FE9F	Object attribute memory (OAM)
FEA0	FEFF	Not usable	Nintendo says use of this area is prohibited.
FF00	FF7F	I/O Registers
FF80	FFFE	High RAM (HRAM)
FFFF	FFFF	Interrupt Enable register (IE)
*/

type MemReadWriter interface {
	Read(addr uint16) byte
	Write(addr uint16, b byte)
}

type Memory struct {
	mem       [0x10000]byte
	cartridge *cartridge.Cartridge
}

func NewMemory(c *cartridge.Cartridge) *Memory {
	mem := [0x10000]byte{}

	for i := range 0x8000 {
		mem[i] = c.Rom[i]
	}

	return &Memory{
		mem:       mem,
		cartridge: c,
	}
}

func (m *Memory) Read(addr uint16) byte {
	// Reading from ROM memory bank
	if addr >= 0x4000 && addr <= 0x7FFF {
		return m.cartridge.Rom[(addr-0x4000)+uint16(m.cartridge.CurrentROMBank*0x4000)]
	}

	// Reading from RAM memory bank
	if addr >= 0xA000 && addr <= 0xBFFF {
		return m.cartridge.RamBanks[(addr-0xA000)+uint16(m.cartridge.CurrentRamBank*0x2000)]
	}

	// Echo RAM (mirror of C000–DDFF)	Nintendo says use of this area is prohibited.
	if addr >= 0xE000 && addr <= 0xFDFF {
		return m.mem[addr]
	}

	// Object attribute memory (OAM)
	if addr >= 0xFE00 && addr <= 0xFE9F {
		// TODO: Not implemented yet
	}

	// Not usable	Nintendo says use of this area is prohibited.
	if addr >= 0xFEA0 && addr <= 0xFEFF {
		return 0
	}

	// I/O Registers
	if addr >= 0xFF00 && addr <= 0xFF7F {
		// TODO: Not implemented yet
	}

	// Interrupt enable register (IE)
	if addr == 0xFFFF {
		// TODO: Not implemented yet
	}

	return m.mem[addr]
}

func (m *Memory) Write(addr uint16, b byte) {
	// ROM Bank
	if addr <= 0x7FFF {
		return
	}

	//8000	9FFF	8 KiB Video RAM (VRAM)	In CGB mode, switchable bank 0/1

	// Writing to RAM memory bank
	if addr >= 0xA000 && addr <= 0xBFFF {
		m.cartridge.RamBanks[(addr-0xA000)+uint16(m.cartridge.CurrentRamBank*0x2000)] = b
		return
	}

	// Echo RAM
	if addr >= 0xE000 && addr <= 0xFDFF {
		m.mem[addr] = b
		m.mem[addr-0x2000] = b
		return
	}

	// Object attribute memory (OAM)
	if addr >= 0xFE00 && addr <= 0xFE9F {
		// TODO: Not implemented yet
	}

	// Not usable	Nintendo says use of this area is prohibited.
	if addr >= 0xFEA0 && addr <= 0xFEFF {
		return
	}

	// I/O Registers
	if addr >= 0xFF00 && addr <= 0xFF7F {
		// TODO: Not implemented yet
	}

	// Interrupt enable register (IE)
	if addr == 0xFFFF {
		// TODO: Not implemented yet
	}

	m.mem[addr] = b
}
