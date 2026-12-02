// BeatPet: tiny desktop pets that dance to the music you are playing.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/lumiocraft/beatpet/internal/pet"
)

var version = "1.5.1"

func main() {
	var (
		gifOut  = flag.String("export-gif", "", "write a demo dance to this .gif file and exit")
		sheet   = flag.String("export-sheet", "", "write a PNG sheet of every pet and exit")
		scale   = flag.Float64("scale", 0, "pet size multiplier (0.6 tiny .. 1.4 large); default uses your saved size")
		selftst = flag.Bool("selftest", false, "run a short automatic check of the window and exit")
		showVer = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()
	if *scale != 0 && (*scale < 0.6 || *scale > 1.4) {
		fmt.Fprintln(os.Stderr, "beatpet: -scale must be between 0.6 and 1.4 (0 uses your saved size)")
		os.Exit(2)
	}
	switch {
	case *showVer:
		fmt.Println("BeatPet", version)
	case *gifOut != "":
		s := *scale
		if s <= 0 {
			s = 0.8
		}
		bg := color.RGBA{0xf5, 0xf1, 0xe8, 0xff}
		var frames []*image.RGBA
		for i, k := range [][]pet.Kind{{pet.Cat}, {pet.Bunny, pet.Panda}, {pet.Robot, pet.Cat, pet.Ghost}} {
			_ = i
			frames = append(frames, pet.DemoFrames(s, 124, 3.2, bg, k...)...)
		}
		frames = pad(frames, bg)
		f, err := os.Create(*gifOut)
		check(err)
		defer f.Close()
		check(pet.WriteGIF(f, frames, 4))
	case *sheet != "":
		check(writeSheet(*sheet))
	default:
		if err := run(*scale, *selftst); err != nil {
			fmt.Fprintln(os.Stderr, "beatpet:", err)
			os.Exit(1)
		}
	}
}

// pad centres every frame on the largest canvas so the GIF has one size.
func pad(fr []*image.RGBA, bg color.RGBA) []*image.RGBA {
	w, h := 0, 0
	for _, f := range fr {
		if f.Bounds().Dx() > w {
			w = f.Bounds().Dx()
		}
		if f.Bounds().Dy() > h {
			h = f.Bounds().Dy()
		}
	}
	out := make([]*image.RGBA, len(fr))
	for i, f := range fr {
		o := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(o, o.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
		off := image.Pt((w-f.Bounds().Dx())/2, 0)
		draw.Draw(o, f.Bounds().Add(off), f, image.Point{}, draw.Src)
		out[i] = o
	}
	return out
}

func writeSheet(path string) error {
	bg := color.RGBA{0xf5, 0xf1, 0xe8, 0xff}
	r := pet.NewRenderer(int(pet.NumKinds), 0.75)
	var kinds []pet.Kind
	for k := pet.Kind(0); k < pet.NumKinds; k++ {
		kinds = append(kinds, k)
	}
	m := pet.NewModel(5, kinds...)
	m.Style = pet.Bounce
	for i := 0; i < 40; i++ {
		m.Update(1.0/30, beatOut(i))
	}
	img := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	draw.Draw(img, img.Bounds(), r.Render(m.Scene()), image.Point{}, draw.Over)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
