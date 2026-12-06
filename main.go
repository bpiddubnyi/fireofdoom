package main

import (
	"log"
	v2 "math/rand/v2"
	"time"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/sdl"
)

const (
	maxTemp     = 36
	maxWind     = 32
	maxCooldown = 16

	sizeX = 320
	sizeY = 200

	scale = 4 // window size multiplier

	stepsPerSec = 30 // fire simulation speed, independent of frame rate
	step        = time.Second / stepsPerSec
)

type color struct {
	r uint8
	g uint8
	b uint8
}

func (c color) isBlack() bool {
	return c.r == 0 && c.g == 0 && c.b == 0
}

var firePalette [maxTemp + 1]color

func init() {
	ch := func(v float64) uint8 {
		return uint8(255 * min(1, max(0, v)))
	}
	for i := range firePalette {
		t := float64(i) / maxTemp * 3
		firePalette[i] = color{
			r: ch(t * 1.5), g: ch(t*0.75 - 1), b: ch(t - 2),
		}
	}
}

// bounded maps 32 random bits to 0..n-1 without a division.
func bounded(r uint32, n int) int {
	return int((uint64(r) * uint64(n)) >> 32)
}

type fireTexture struct {
	data [sizeX * sizeY * 4]byte
	tex  *sdl.Texture
}

func newFireTexture(rnd *sdl.Renderer) *fireTexture {
	tex, err := rnd.CreateTexture(sdl.PIXELFORMAT_RGBA32, sdl.TEXTUREACCESS_STREAMING, sizeX, sizeY)
	if err != nil {
		log.Fatalf("create texture: %s", err)
	}
	_ = tex.SetScaleMode(sdl.SCALEMODE_NEAREST)
	return &fireTexture{
		tex: tex,
	}
}

func (*fireTexture) index(x, y int) int {
	return (y*sizeX + x) * 4
}

func (tex *fireTexture) setPixel(x, y int, c color) {
	i := tex.index(x, y)
	tex.data[i] = c.r
	tex.data[i+1] = c.g
	tex.data[i+2] = c.b
	tex.data[i+3] = 255
}

func (tex *fireTexture) render(rnd *sdl.Renderer) {
	_ = tex.tex.Update(nil, tex.data[:], sizeX*4)
	_ = rnd.RenderTexture(tex.tex, nil, nil)
}

func (tex *fireTexture) destroy() {
	tex.tex.Destroy()
}

func main() {
	defer binsdl.Load().Unload()
	defer sdl.Quit()

	err := sdl.Init(sdl.INIT_VIDEO)
	if err != nil {
		log.Fatalf("sdl init: %s", err)
	}

	win, rnd, err := sdl.CreateWindowAndRenderer("fire of doom", sizeX*scale, sizeY*scale, sdl.WINDOW_HIGH_PIXEL_DENSITY)
	if err != nil {
		log.Fatalf("create window: %s", err)
	}
	defer rnd.Destroy()
	defer win.Destroy()

	if err = rnd.SetLogicalPresentation(sizeX, sizeY, sdl.LOGICAL_PRESENTATION_INTEGER_SCALE); err != nil {
		log.Fatalf("logical presentation: %s", err)
	}

	_ = rnd.SetVSync(1)

	fire := [sizeY][sizeX]uint8{}
	for x := range fire[sizeY-1] {
		fire[sizeY-1][x] = maxTemp
	}

	wind := 0
	cooldown := 1 // stretches the cooling curve: bigger = taller fire
	debug := false
	fullscreen := false

	lastStep := time.Now().Add(-step)

	tex := newFireTexture(rnd)
	defer tex.destroy()

	if err = sdl.RunLoop(func() error {
		var event sdl.Event

		for sdl.PollEvent(&event) {
			switch event.Type {
			case sdl.EVENT_QUIT:
				return sdl.EndLoop
			case sdl.EVENT_KEY_DOWN:
				switch event.KeyboardEvent().Key {
				case sdl.K_LEFT:
					wind = max(wind-2, -maxWind)
				case sdl.K_RIGHT:
					wind = min(wind+2, maxWind)
				case sdl.K_UP:
					cooldown = min(cooldown+1, maxCooldown)
				case sdl.K_DOWN:
					cooldown = max(cooldown-1, 1)
				case sdl.K_D:
					debug = !debug
				case sdl.K_F:
					fullscreen = !fullscreen
					_ = win.SetFullscreen(fullscreen)
				case sdl.K_Q:
					for x := range fire[sizeY-1] {
						fire[sizeY-1][x] = 0
					}
				}
			}
		}

		// The picture only changes once per step, so sleep until the next
		// one instead of redrawing the same frame at the display refresh rate.
		if d := time.Until(lastStep.Add(step)); d > 0 {
			time.Sleep(d)
			return nil
		}
		lastStep = time.Now()

		_ = rnd.SetDrawColor(0, 0, 0, 255)
		_ = rnd.Clear()

		for y := range sizeY - 1 {
			for x := range sizeX {
				r := v2.Uint64()               // one random number per pixel, split into bits
				w := bounded(uint32(r), 3) - 1 // jitter: -1, 0, +1
				if wind > 0 {
					w += bounded(uint32(r>>32), wind)
				} else if wind < 0 {
					w -= bounded(uint32(r>>32), -wind)
				}
				src := fire[y+1][x]
				h := uint8(int(r>>16&1) * cooldown)
				dx := (sizeX + x + w) % sizeX
				fire[y][dx] = src - min(src, h)
			}
		}

		allBlack := true
		for y := range sizeY {
			for x := range sizeX {
				c := firePalette[fire[y][x]]
				if allBlack && !c.isBlack() {
					allBlack = false
				}
				tex.setPixel(x, y, c)
			}
		}

		tex.render(rnd)

		if debug {
			_ = rnd.SetDrawColor(255, 255, 255, 255)
			_ = rnd.DebugTextFormat(1, 1, "wind: %d", wind)
			_ = rnd.DebugTextFormat(1, 10, "cooldown: %d", cooldown)
		}

		_ = rnd.Present()

		if allBlack {
			return sdl.EndLoop
		}
		return nil
	}); err != nil {
		log.Fatalf("run: %s", err)
	}
}
