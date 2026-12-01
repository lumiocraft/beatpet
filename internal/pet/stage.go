package pet

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

// NewStageRenderer makes a 360 x 640 portrait canvas for external capture.
// It does not record video or access the screen.
func NewStageRenderer(n int, mode int, captions bool) *Renderer {
	scale := 1.35
	if n == 2 {
		scale = .9
	}
	if n >= 3 {
		scale = .62
	}
	inner := NewRenderer(n, scale)
	return &Renderer{W: 360, H: 640, Stage: mode, Captions: captions, stageInner: inner, img: image.NewRGBA(image.Rect(0, 0, 360, 640))}
}
func (r *Renderer) stageRender(sc Scene) *image.RGBA {
	bg := color.RGBA{245, 241, 232, 255}
	ink := color.RGBA{74, 60, 48, 255}
	switch r.Stage {
	case 2:
		bg = color.RGBA{28, 27, 25, 255}
		ink = color.RGBA{245, 239, 230, 255}
	case 3:
		bg = color.RGBA{0, 255, 0, 255}
	case 4:
		bg = color.RGBA{}
		ink = color.RGBA{245, 241, 232, 255}
	}
	draw.Draw(r.img, r.img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	src := r.stageInner.Render(sc)
	off := image.Pt((360-src.Bounds().Dx())/2, 350-src.Bounds().Dy()/2)
	draw.Draw(r.img, src.Bounds().Add(off), src, image.Point{}, draw.Over)
	if r.Captions {
		label := "VIBE CHECK"
		if sc.BeatLevel > .6 {
			label = "BEAT DROP"
		}
		if sc.Zs > .6 {
			label = "QUIET VIBES"
		}
		stageText(r.img, label, 90, 3, ink)
		stageText(r.img, fmt.Sprintf("COMBO %d", r.Combo), 140, 2, ink)
	}
	// Small beat-linked lower bar, without app chrome.
	w := int(260 * sc.BeatLevel)
	if w < 2 {
		w = 2
	}
	draw.Draw(r.img, image.Rect(50, 540, 50+w, 546), &image.Uniform{ink}, image.Point{}, draw.Src)
	return r.img
}

var stageGlyph = map[rune][]string{
	'A': {"010", "101", "111", "101", "101"}, 'B': {"110", "101", "110", "101", "110"}, 'C': {"011", "100", "100", "100", "011"}, 'D': {"110", "101", "101", "101", "110"}, 'E': {"111", "100", "110", "100", "111"}, 'F': {"111", "100", "110", "100", "100"}, 'G': {"011", "100", "101", "101", "011"}, 'H': {"101", "101", "111", "101", "101"}, 'I': {"111", "010", "010", "010", "111"}, 'K': {"101", "101", "110", "101", "101"}, 'L': {"100", "100", "100", "100", "111"}, 'M': {"10001", "11011", "10101", "10001", "10001"}, 'N': {"1001", "1101", "1011", "1001", "1001"}, 'O': {"010", "101", "101", "101", "010"}, 'P': {"110", "101", "110", "100", "100"}, 'Q': {"010", "101", "101", "111", "011"}, 'R': {"110", "101", "110", "101", "101"}, 'S': {"011", "100", "010", "001", "110"}, 'T': {"111", "010", "010", "010", "010"}, 'U': {"101", "101", "101", "101", "111"}, 'V': {"101", "101", "101", "101", "010"}, 'Y': {"101", "101", "010", "010", "010"},
	'0': {"111", "101", "101", "101", "111"}, '1': {"010", "110", "010", "010", "111"}, '2': {"110", "001", "010", "100", "111"}, '3': {"110", "001", "010", "001", "110"}, '4': {"101", "101", "111", "001", "001"}, '5': {"111", "100", "110", "001", "110"}, '6': {"011", "100", "111", "101", "111"}, '7': {"111", "001", "010", "010", "010"}, '8': {"111", "101", "111", "101", "111"}, '9': {"111", "101", "111", "001", "110"},
}

func stageText(im *image.RGBA, text string, y, s int, c color.RGBA) {
	w := 0
	for _, ch := range text {
		g := stageGlyph[ch]
		if len(g) == 0 {
			w += 3 * s
		} else {
			w += (len(g[0]) + 1) * s
		}
	}
	x := (im.Bounds().Dx() - w) / 2
	for _, ch := range text {
		g := stageGlyph[ch]
		if len(g) == 0 {
			x += 3 * s
			continue
		}
		for yy, row := range g {
			for xx, v := range row {
				if v == '1' {
					draw.Draw(im, image.Rect(x+xx*s, y+yy*s, x+(xx+1)*s, y+(yy+1)*s), &image.Uniform{c}, image.Point{}, draw.Src)
				}
			}
		}
		x += (len(g[0]) + 1) * s
	}
}
