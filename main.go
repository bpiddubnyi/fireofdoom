package main

import (
	"log"
	"math/rand"

	"github.com/Zyko0/go-sdl3/bin/binsdl"
	"github.com/Zyko0/go-sdl3/sdl"
)

const (
	maxTemp = 36
	maxWind = 32

	sizeX = 320
	sizeY = 200

	scale = 4 // window size multiplier
)

var firePalette [maxTemp + 1]sdl.Color

func init() {
	ch := func(v float64) uint8 {
		return uint8(255 * min(1, max(0, v)))
	}
	for i := range firePalette {
		t := float64(i) / maxTemp * 3
		firePalette[i] = sdl.Color{
			R: ch(t), G: ch(t - 1), B: ch(t - 2), A: 255,
		}
	}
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

	fire := [sizeY][sizeX]uint8{}
	for x := range fire[sizeY-1] {
		fire[sizeY-1][x] = maxTemp
	}

	wind := 4
	height := 2
	debug := false
	fullscreen := false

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
					height = max(height-1, 1)
				case sdl.K_DOWN:
					height = min(height+1, maxTemp)
				case sdl.K_D:
					debug = !debug
				case sdl.K_F:
					fullscreen = !fullscreen
					_ = win.SetFullscreen(fullscreen)
				case sdl.K_Q:
					return sdl.EndLoop
				}
			}
		}

		_ = rnd.SetDrawColor(0, 0, 0, 255)
		_ = rnd.Clear()

		for y := 0; y < sizeY-1; y++ {
			for x := 0; x < sizeX; x++ {
				w := rand.Intn(3) - 1 // jitter: -1, 0, +1
				if wind > 0 {
					w += rand.Intn(wind)
				} else if wind < 0 {
					w -= rand.Intn(-wind)
				}
				h := uint8(rand.Intn(2) * height)

				src := fire[y+1][x]
				dx := (sizeX + x + w) % sizeX
				fire[y][dx] = src - min(src, h)
			}
		}

		for y := range sizeY {
			for x := range sizeX {
				color := firePalette[fire[y][x]]
				_ = rnd.SetDrawColor(color.R, color.G, color.B, color.A)
				_ = rnd.RenderPoint(float32(x), float32(y))
			}
		}

		if debug {
			_ = rnd.SetDrawColor(255, 255, 255, 255)
			_ = rnd.DebugTextFormat(1, 1, "w: %d h: %d", wind, height)
		}
		_ = rnd.Present()

		return nil
	}); err != nil {
		log.Fatalf("run: %s", err)
	}
}
