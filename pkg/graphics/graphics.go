package graphics

import (
	"github.com/veandco/go-sdl2/sdl"

	"github.com/gaoliveira21/gameboy.go/pkg/memory"
)

/*
	Tile, an 8×8-pixel chunk of graphics.
	Object, an entry in object attribute memory, composed of 1 or 2 tiles.
	Can be moved independently of the background.
*/

const ScreenWidth = 1024
const ScreenHeight = 768

type PPU struct {
	mem      memory.MemReadWriter
	screen   [160][144][3]uint8
	window   *sdl.Window
	renderer *sdl.Renderer
}

func NewPPU(mem memory.MemReadWriter) *PPU {
	window, renderer, err := sdl.CreateWindowAndRenderer(ScreenWidth, ScreenHeight, 0)
	if err != nil {
		panic(err)
	}

	return &PPU{
		mem:      mem,
		window:   window,
		renderer: renderer,
	}
}

func (p *PPU) Update(cycles uint) {

}

func (p *PPU) Render() {
	_ = p.fetchObjects()
}

func (p *PPU) fetchObjects() []*OAMEntry {
	entries := []*OAMEntry{}

	for sprite := 0; sprite < 40*4; sprite += 4 {
		oamEntry := NewOAMEntry(
			p.mem.Read(0xFE00+uint16(sprite))-16, // TODO: maybe sub the offset later
			p.mem.Read(0xFE00+uint16(sprite+1))-8,
			p.mem.Read(0xFE00+uint16(sprite+2)),
			p.mem.Read(0xFE00+uint16(sprite+3)),
		)

		entries = append(entries, oamEntry)
	}

	return entries
}

// TODO: create a tile structure to decode the data
func (p *PPU) FetchTiles() []byte {
	tiles := []byte{}

	for addr := uint16(0x8000); addr <= 0x97FF; addr++ {
		tiles = append(tiles, p.mem.Read(addr))
	}

	return tiles
}

func (p *PPU) GetWindowPosition() (x int32, y int32) {
	return p.window.GetPosition()
}
