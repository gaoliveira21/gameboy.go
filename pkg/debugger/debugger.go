package debugger

import (
	"unsafe"

	"github.com/gaoliveira21/gameboy.go/pkg/cartridge"
	"github.com/gaoliveira21/gameboy.go/pkg/graphics"
	"github.com/veandco/go-sdl2/sdl"
)

const Scale = 4
const ScreenWidth = 16 * 8 * Scale
const ScreenHeight = 32 * 8 * Scale

var TileColors = [4]uint32{
	0xFFFFFFFF,
	0xFFAAAAAA,
	0xFF111111,
	0xFF000000,
}

var darkGrey = uint32(0xFF111111)

type Debugger struct {
	cartridge *cartridge.Cartridge
	ppu       *graphics.PPU
	window    *sdl.Window
	renderer  *sdl.Renderer
	texture   *sdl.Texture
	surface   *sdl.Surface
}

func NewDebugger(xPos int32, yPos int32) *Debugger {
	window, renderer, err := sdl.CreateWindowAndRenderer(ScreenWidth, ScreenHeight, 0)
	if err != nil {
		panic(err)
	}

	surface, err := sdl.CreateRGBSurface(
		0,
		ScreenWidth+(16*Scale),
		ScreenHeight+(64*Scale),
		32,
		0x00FF0000,
		0x0000FF00,
		0x000000FF,
		0xFF000000,
	)

	texture, err := renderer.CreateTexture(
		sdl.PIXELFORMAT_ARGB8888,
		sdl.TEXTUREACCESS_STREAMING,
		ScreenWidth+(16*Scale),
		ScreenHeight+(64*Scale),
	)
	if err != nil {
		panic(err)
	}

	window.SetPosition(xPos, yPos)

	d := &Debugger{
		window:   window,
		renderer: renderer,
		texture:  texture,
		surface:  surface,
	}

	return d
}

func (d *Debugger) Update() {
	xDraw := 0
	yDraw := 0
	tileIdx := 0

	rect := &sdl.Rect{}
	rect.X = 0
	rect.Y = 0
	rect.W = d.surface.W
	rect.H = d.surface.H

	d.surface.FillRect(rect, darkGrey)

	tiles := d.ppu.FetchTiles()

	for y := range 24 {
		for x := range 16 {
			d.renderTile(tiles, tileIdx, xDraw+(x*Scale), yDraw+(y*Scale))
			xDraw += 8 * Scale
			tileIdx++
		}

		yDraw += 8 * Scale
		xDraw = 0
	}

	d.texture.Update(
		nil,
		unsafe.Pointer(unsafe.SliceData(d.surface.Pixels())),
		int(d.surface.Pitch),
	)
	d.renderer.Clear()
	d.renderer.Copy(d.texture, nil, nil)
	d.renderer.Present()
}

func (d *Debugger) AddCartridge(c *cartridge.Cartridge) *Debugger {
	d.cartridge = c
	return d
}

func (d *Debugger) AddPPU(ppu *graphics.PPU) *Debugger {
	d.ppu = ppu
	return d
}

func (d *Debugger) renderTile(tiles []byte, index int, x int, y int) {
	for tile := 0; tile < 16; tile += 2 {
		b1 := tiles[index*16+tile]
		b2 := tiles[index*16+tile+1]

		for bit := 7; bit >= 0; bit-- {
			hi := (b1 & (1 << bit)) >> bit
			lo := (b2 & (1 << bit)) >> bit

			color := (hi << 1) | lo

			r := &sdl.Rect{}
			r.X = int32(x + ((7 - bit) * Scale))
			r.Y = int32(y + ((tile / 2) * Scale))
			r.W = Scale
			r.H = Scale

			d.surface.FillRect(r, TileColors[color])
		}
	}
}
