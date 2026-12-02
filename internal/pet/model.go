// Package pet holds the platform independent part of BeatPet: the
// dance choreography and the vector renderer for the pets.
package pet

import (
	"math"
	"math/rand"

	"github.com/lumiocraft/beatpet/internal/beat"
)

// Kind picks the character.
type Kind int

const (
	Cat Kind = iota
	Bunny
	Panda
	Robot
	Ghost
	Penguin
	Frog
	Axolotl
	NumKinds
)

// Names are the menu labels.
var Names = [NumKinds]string{"Cat", "Bunny", "Panda", "Robot", "Ghost", "Penguin", "Frog", "Axolotl"}

// Style is a dance.
type Style int

const (
	Bounce Style = iota
	Sway
	Wave
	Spin
	Headbang
	Disco
	NumStyles
	Auto Style = -1 // change dance every 16 beats
)

// StyleNames are the menu labels.
var StyleNames = [NumStyles]string{"Bounce", "Sway", "Wave", "Spin", "Headbang", "Disco"}

// Note is a floating music note or heart.
type Note struct {
	X, Y, VX, VY, Age float64
	Shape             int // 0 eighth note, 1 beamed notes, 2 heart, 3 star
	Col               int
}

// Pose is everything the renderer needs for one pet.
type Pose struct {
	Kind     Kind
	Jump     float64 // design units the pet is off the floor
	Squash   float64 // -0.15..0.15, positive squashes down
	Lean     float64 // radians
	ArmL     float64 // 0 down .. 1 straight up
	ArmR     float64
	Turn     float64 // horizontal scale, -1..1 (spin)
	Mouth    float64 // 0 closed .. 1 wide open
	Eyes     int     // 0 open, 1 happy, 2 asleep
	Pulse    float64 // 1 on the beat, decays
	Tail     float64 // -1..1
	Level    float64 // music energy 0..1
	Sleeping bool
}

// Scene is a full frame: the pets plus the floating notes.
type Scene struct {
	Poses     []Pose
	Notes     []Note
	BeatLevel float64
	Col       int     // colour index for the beat notes
	Zs        float64 // 0..1, sleepy Zs
}

// Model is the choreographer. Feed it the detector output each frame.
type Model struct {
	rng       *rand.Rand
	Kinds     []Kind
	Style     Style // Auto or a fixed dance
	phase     float64
	beats     int
	cur       Style
	energy    float64
	beatLevel float64
	t         float64
	notes     []Note
	col       int
	blinkIn   float64
	blinkT    float64
	silence   float64
	sleepy    float64
	petT      float64
	bpm       float64
	lastSeen  float64
}

// NewModel returns a model for the given crew (one to three kinds).
func NewModel(seed int64, kinds ...Kind) *Model {
	if len(kinds) == 0 {
		kinds = []Kind{Cat}
	}
	m := &Model{rng: rand.New(rand.NewSource(seed)), Kinds: validKinds(kinds), Style: Auto, blinkIn: 2.5, blinkT: -1, bpm: 110}
	return m
}

// SetCrew changes the characters.
func (m *Model) SetCrew(kinds ...Kind) { m.Kinds = validKinds(kinds) }

// Pet makes the pets do a happy hop (clicked).
func (m *Model) Pet() { m.petT = 0.9; m.beatLevel = 1; m.spawn(2, 2) }

// Busy reports whether the scene is animating (the overlay uses it to pick a frame rate).
func (m *Model) Busy() bool {
	return m.energy > 0.02 || len(m.notes) > 0 || m.petT > 0 || m.beatLevel > 0.02
}

// Asleep reports whether the pets are in deep sleep.
func (m *Model) Asleep() bool { return m.sleepy >= 1 }

// Beats returns how many beats have been counted.
func (m *Model) Beats() int { return m.beats }

func wrap(x float64) float64 { return x - math.Floor(x) }

func (m *Model) spawn(n, shape int) {
	w := float64(len(m.Kinds)) * PetW
	for i := 0; i < n; i++ {
		m.notes = append(m.notes, Note{
			X: 20 + m.rng.Float64()*(w-40), Y: 70 + m.rng.Float64()*30,
			VX: (m.rng.Float64() - 0.5) * 30, VY: -(40 + m.rng.Float64()*35),
			Shape: shape, Col: m.rng.Intn(len(Palette)),
		})
	}
}

// Update advances the animation dt seconds with the latest detector output.
func (m *Model) Update(dt float64, in beat.Output) {
	if dt <= 0 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return
	}
	if dt > 1 {
		dt = 1
	}
	if math.IsNaN(in.Level) || math.IsInf(in.Level, 0) {
		in.Level = 0
	}
	in.Level = math.Max(0, math.Min(1, in.Level))
	if math.IsNaN(in.BPM) || math.IsInf(in.BPM, 0) || in.BPM < 0 || in.BPM > 300 {
		in.BPM = 0
	}

	m.t += dt
	if in.BPM > 0 {
		m.bpm = in.BPM
	}
	if in.Playing {
		m.silence = 0
		m.sleepy = math.Max(0, m.sleepy-dt*2)
	} else {
		m.silence += dt
		if m.silence > 3 {
			m.sleepy = math.Min(1, m.sleepy+dt/6)
		}
	}
	target := 0.0
	if in.Playing {
		target = in.Level
	}
	m.energy += (target - m.energy) * (1 - math.Exp(-dt/0.25))

	if in.Beat {
		err := m.phase
		if err > 0.5 {
			err -= 1
		}
		m.phase -= err * 0.75 // lock to the beat without a visible jump
		m.beatLevel = 1
		if in.Strong || m.beats%2 == 0 {
			m.spawn(1, []int{0, 1, 3}[m.rng.Intn(3)])
		}
		if in.Strong {
			m.spawn(1, 2)
		}
	}
	if in.Playing {
		m.phase += dt * m.bpm / 60
	}
	for m.phase >= 1 {
		m.phase--
		m.beats++
		m.col = (m.col + 1) % len(Palette)
		if m.Style == Auto && m.beats%16 == 0 {
			m.cur = Style(m.rng.Intn(int(NumStyles)))
		}
	}
	for m.phase < 0 {
		m.phase++
	}
	m.beatLevel = math.Max(0, m.beatLevel-dt*3)
	m.petT = math.Max(0, m.petT-dt)

	// notes
	k := 0
	for _, n := range m.notes {
		n.Age += dt
		n.X += n.VX * dt
		n.Y += n.VY * dt
		n.VX += math.Sin(m.t*3+n.Y*0.05) * 20 * dt
		if n.Age < 1.7 {
			m.notes[k] = n
			k++
		}
	}
	m.notes = m.notes[:k]

	m.blinkIn -= dt
	if m.blinkIn <= 0 && m.blinkT < 0 {
		m.blinkT = 0
		m.blinkIn = 2 + m.rng.Float64()*3
	}
	if m.blinkT >= 0 {
		m.blinkT += dt
		if m.blinkT > 0.13 {
			m.blinkT = -1
		}
	}
}

// IntervalMS suggests the delay until the next frame.
func (m *Model) IntervalMS() int {
	switch {
	case m.Busy():
		return 16
	case m.sleepy > 0:
		return 66
	}
	return 100
}

// Scene builds the current frame.
func (m *Model) Scene() Scene {
	sc := Scene{Notes: m.notes, BeatLevel: m.beatLevel * (0.3 + 0.7*m.energy), Col: m.col}
	sc.Zs = m.sleepy
	st := m.Style
	if st == Auto {
		st = m.cur
	}
	for i, k := range m.Kinds {
		s := Style((int(st) + i*2) % int(NumStyles)) // the band members do different moves
		if m.Style != Auto {
			s = st
		}
		sc.Poses = append(sc.Poses, m.pose(k, s, i))
	}
	return sc
}

func (m *Model) pose(k Kind, s Style, idx int) Pose {
	p := Pose{Kind: k, Turn: 1}
	e := m.energy
	amp := 0.35 + 0.65*e
	ph := wrap(m.phase + 0.07*float64(idx)) // members are a hair apart
	pulse := math.Exp(-ph * 4.5)
	bounce := math.Abs(math.Sin(math.Pi * ph))
	bc := float64(m.beats) + ph
	alt := math.Sin(math.Pi * bc)
	p.Pulse = pulse * m.beatLevelGate()
	p.Level = e
	p.Turn = 1
	if m.energy < 0.03 && m.silence > 0 {
		// quiet: breathe, blink, doze
		br := math.Sin(m.t*2) * 0.015
		p.Squash = br
		p.Lean = math.Sin(m.t*0.9+float64(idx)) * 0.02 * (1 - m.sleepy)
		p.ArmL, p.ArmR = 0.05, 0.05
		switch {
		case m.sleepy >= 0.5:
			p.Eyes, p.Sleeping = 2, true
		case m.sleepy > 0:
			p.Eyes = 2
		case m.blinkT >= 0:
			p.Eyes = 2
		}
		p.Tail = math.Sin(m.t*1.5) * 0.3 * (1 - m.sleepy)
		m.petFx(&p)
		return p
	}
	switch s {
	case Bounce:
		p.Jump = bounce * 22 * amp
		p.Squash = 0.09 * pulse * amp
		p.ArmL, p.ArmR = 0.25+0.5*pulse, 0.25+0.5*pulse
	case Sway:
		p.Lean = 0.17 * alt * amp
		p.Jump = bounce * 6 * amp
		p.ArmL, p.ArmR = 0.5+0.45*alt, 0.5-0.45*alt
	case Wave:
		p.Jump = bounce * 9 * amp
		p.ArmL = 0.55 + 0.45*alt
		p.ArmR = 0.55 - 0.45*alt
		p.Lean = 0.05 * alt
	case Spin:
		p.Turn = math.Cos(2 * math.Pi * (math.Mod(bc, 4)) / 4)
		if math.Abs(p.Turn) < 0.12 {
			p.Turn = math.Copysign(0.12, p.Turn)
		}
		p.Jump = bounce * 16 * amp
		p.ArmL, p.ArmR = 0.8, 0.8
	case Headbang:
		p.Lean = 0.24 * pulse * amp
		p.Squash = 0.06 * pulse
		p.Jump = 2
		p.ArmL, p.ArmR = 0.55+0.35*pulse, 0.55+0.35*pulse
	case Disco:
		p.Lean = 0.1 * alt * amp
		p.Jump = bounce * 8 * amp
		p.ArmR = 0.55 + 0.45*alt
		p.ArmL = 0.15 - 0.1*alt
		p.Squash = 0.05 * pulse
	}
	p.Tail = math.Sin(math.Pi*bc) * amp
	p.Mouth = math.Min(1, e*0.95*(0.35+pulse))
	if e > 0.45 || s == Sway {
		p.Eyes = 1
	}
	if p.Eyes == 0 && m.blinkT >= 0 {
		p.Eyes = 2
	}
	m.petFx(&p)
	return p
}

func (m *Model) beatLevelGate() float64 { return 1 }

// petFx adds the happy hop after a click.
func (m *Model) petFx(p *Pose) {
	if m.petT > 0 {
		x := 1 - m.petT/0.9
		p.Jump += math.Abs(math.Sin(x*math.Pi*2)) * 18 * m.petT
		p.Eyes = 1
		p.Mouth = 0.5
		p.ArmL, p.ArmR = 0.9, 0.9
		p.Sleeping = false
	}
}

// CalmScene keeps expressions but removes large movement and flashing effects.
// It copies the pose slice, so the caller's source scene is never changed.
func CalmScene(sc Scene) Scene {
	sc.Poses = append([]Pose(nil), sc.Poses...)
	sc.Notes = nil
	sc.BeatLevel = 0
	for i := range sc.Poses {
		p := &sc.Poses[i]
		p.Jump = 0
		p.Lean *= .15
		p.Squash *= .15
		p.ArmL *= .15
		p.ArmR *= .15
		p.Tail *= .15
		p.Pulse = 0
		p.Turn = 1
	}
	return sc
}

// validKinds owns its copy so callers cannot mutate a live model's crew.
func validKinds(in []Kind) []Kind {
	if len(in) == 0 {
		return []Kind{Cat}
	}
	if len(in) > 16 {
		in = in[:16]
	}
	out := append([]Kind(nil), in...)
	for i, k := range out {
		if k < 0 || k >= NumKinds {
			out[i] = Cat
		}
	}
	return out
}
