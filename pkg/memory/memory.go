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

	ly byte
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

	}

	// Not usable	Nintendo says use of this area is prohibited.
	if addr >= 0xFEA0 && addr <= 0xFEFF {
		return 0
	}

	// I/O Registers
	if addr >= 0xFF00 && addr <= 0xFF7F {
		if addr == 0xFF44 { // Not Implemented yet
			m.ly += 1
			return m.ly
		}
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
	}

	// Not usable	Nintendo says use of this area is prohibited.
	if addr >= 0xFEA0 && addr <= 0xFEFF {
		return
	}

	// I/O Registers
	if addr >= 0xFF00 && addr <= 0xFF7F {
		if addr == 0xFF04 { // Writing any value  to DIV Register resets it to 0x00
			m.mem[addr] = 0x0
			return
		}

		if addr == 0xFF46 {
			m.dma(b)
		}
	}

	m.mem[addr] = b
}

func (m *Memory) dma(data byte) {
	// Source address is divided by 0x100
	// so we have to multiply it by 0x100
	// to find the real source address
	sourceAddr := uint16(data) * 0x100
	for i := 0xFE00; i <= 0xFE9F; i++ {
		m.Write(uint16(i), m.Read(sourceAddr+uint16(i)))
	}
}
