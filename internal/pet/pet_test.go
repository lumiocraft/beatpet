package pet

import (
	"math"
	"testing"

	"github.com/lumiocraft/lumio-beatpet/internal/beat"
)

func TestRenderAllKinds(t *testing.T) {
	for k := Kind(0); k < NumKinds; k++ {
		m := NewModel(1, k)
		r := NewRenderer(1, 1)
		for i := 0; i < 90; i++ {
			m.Update(1.0/30, beat.Output{Level: 0.8, Playing: true, Beat: i%15 == 0, Strong: i%30 == 0, BPM: 120})
		}
		img := r.Render(m.Scene())
		n := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				n++
			}
		}
		if n < 5000 {
			t.Errorf("%s: only %d visible pixels", Names[k], n)
		}
	}
}

func TestAllStylesMoveAndStayBounded(t *testing.T) {
	for s := Style(0); s < NumStyles; s++ {
		m := NewModel(2, Cat, Bunny, Panda)
		m.Style = s
		maxJ, minTurn := 0.0, 1.0
		for i := 0; i < 600; i++ {
			m.Update(1.0/60, beat.Output{Level: 0.9, Playing: true, Beat: i%30 == 0, BPM: 120})
			for _, p := range m.Scene().Poses {
				if math.IsNaN(p.Jump) || math.IsNaN(p.Lean) || math.IsNaN(p.Turn) {
					t.Fatalf("%s: NaN pose", StyleNames[s])
				}
				maxJ = math.Max(maxJ, p.Jump)
				minTurn = math.Min(minTurn, math.Abs(p.Turn))
				if p.Jump > 40 || math.Abs(p.Lean) > 0.5 {
					t.Fatalf("%s: runaway pose %+v", StyleNames[s], p)
				}
			}
		}
		if s != Headbang && s != Sway && maxJ < 3 {
			t.Errorf("%s never left the floor", StyleNames[s])
		}
	}
}

func TestSleepsInSilence(t *testing.T) {
	m := NewModel(3, Ghost)
	for i := 0; i < 60*20; i++ {
		m.Update(1.0/60, beat.Output{Playing: false})
	}
	if !m.Asleep() || !m.Scene().Poses[0].Sleeping {
		t.Fatal("pets should be asleep after 20 s of silence")
	}
	m.Update(1.0/60, beat.Output{Playing: true, Level: 0.6})
	if m.Asleep() && m.sleepy > 0.99 {
		t.Fatal("music should wake them")
	}
}

func TestCalmScene(t *testing.T) {
	m := NewModel(2, 0)
	for i := 0; i < 100; i++ {
		m.Update(1.0/30, beat.Output{Level: .9, Playing: true, Beat: i%15 == 0, Strong: true, BPM: 120})
	}
	original := m.Scene()
	calm := CalmScene(original)
	if len(calm.Notes) != 0 || calm.BeatLevel != 0 {
		t.Fatal("calm effects still present")
	}
	if len(calm.Poses) != len(original.Poses) {
		t.Fatal("poses lost")
	}
	for _, p := range calm.Poses {
		if p.Jump != 0 || p.Pulse != 0 || p.Turn != 1 {
			t.Fatal("large motion remains")
		}
	}
	if len(calm.Poses) > 0 {
		calm.Poses[0].Mouth = 999
		if original.Poses[0].Mouth == 999 {
			t.Fatal("modified original scene")
		}
	}
}

func TestOwnedAndValidatedCrew(t *testing.T) {
	k := []Kind{0, Kind(999), Kind(-1)}
	m := NewModel(1, k...)
	k[0] = Kind(999)
	for _, x := range m.Kinds {
		if x < 0 || x >= NumKinds {
			t.Fatal("invalid kind")
		}
	}
	m.SetCrew()
	if len(m.Kinds) != 1 {
		t.Fatal("empty crew")
	}
	m.SetCrew(Kind(-2))
	if m.Kinds[0] != 0 {
		t.Fatal("invalid crew not fixed")
	}
}
func TestInvalidModelInput(t *testing.T) {
	m := NewModel(1, 0)
	for _, dt := range []float64{math.NaN(), math.Inf(1), -2, 0} {
		m.Update(dt, beat.Output{Level: math.NaN(), BPM: math.Inf(1)})
	}
	m.Update(.1, beat.Output{Level: math.NaN(), BPM: math.Inf(1), Playing: true})
	sc := m.Scene()
	r := NewRenderer(1, 1)
	if r.Render(sc) == nil {
		t.Fatal("no image")
	}
	if math.IsNaN(m.energy) || math.IsNaN(m.phase) {
		t.Fatal("model poisoned")
	}
}
func TestRendererScaleBounds(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), -3, 1e9} {
		r := NewRenderer(1, v)
		if r.W < 1 || r.W > PetW*4 || r.H < 1 || r.H > PetH*4 {
			t.Fatal("unbounded renderer")
		}
	}
}

func TestStageCanvas(t *testing.T) {
	m := NewModel(1, 0, 1, 2)
	for mode := 1; mode <= 4; mode++ {
		r := NewStageRenderer(3, mode, true)
		r.Combo = 42
		im := r.Render(m.Scene())
		if im.Bounds().Dx() != 360 || im.Bounds().Dy() != 640 {
			t.Fatal("not portrait")
		}
		if mode == 4 && im.RGBAAt(0, 0).A != 0 {
			t.Fatal("not transparent")
		}
		if mode == 3 && im.RGBAAt(0, 0).G != 255 {
			t.Fatal("not green")
		}
	}
}
