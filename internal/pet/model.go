package pet

import (
	"math"
	"math/rand"
)

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }

// Input is one tick of the outside world.
type Input struct {
	Cursor  Point // cursor position in screen pixels
	Work    Rect  // work area (screen minus taskbar)
	Click   bool  // the user clicked the pet this tick
	Drag    bool  // the user is dragging the pet right now
	CanvasW int   // canvas width, for heart spawn positions
	CanvasH int
}

// Mode is the pet's current behaviour.
type Mode int

const (
	ModeIdle Mode = iota
	ModeChase
	ModePounce
	ModePetted
	ModeDizzy
	ModeSleep
	ModeFall
	ModeDrag
)

// Model is the pet's brain: it turns cursor movement into behaviour and
// exposes a Pose for the renderer. It has no Windows dependencies so it can be
// tested and animated anywhere.
type Model struct {
	Char    int
	Follow  bool
	Pos     Point // ground point of the pet, in screen pixels
	Vel     Point
	Mode    Mode
	modeT   float64
	t       float64
	cursor  Point
	lastCur Point
	curIdle float64
	curSpd  float64
	haveCur bool
	blinkT  float64
	blink   float64
	squash  float64
	hop     float64
	lean    float64
	hearts  []Heart
	rnd     *rand.Rand
	work    Rect
	restY   float64 // ground line of the work area
}

// NewModel creates a pet at the bottom-right of a 1920x1080 screen.
func NewModel(seed int64) *Model {
	m := &Model{
		rnd:    rand.New(rand.NewSource(seed)),
		work:   Rect{0, 0, 1920, 1080},
		Follow: true,
	}
	m.Pos = Point{1680, 1000}
	m.restY = 1000
	m.blinkT = 2 + m.rnd.Float64()*3
	return m
}

// SetChar selects a critter by index.
func (m *Model) SetChar(i int) {
	if i < 0 || i >= len(Critters) {
		i = 0
	}
	m.Char = i
}

// SetWork tells the model where it may roam.
func (m *Model) SetWork(r Rect) {
	if r.W < 200 || r.H < 200 {
		return
	}
	m.work = r
	m.restY = r.Y + r.H
}

// Pet triggers the happy reaction (a click or a double click on the pet).
func (m *Model) Pet(w, h int) {
	m.Mode = ModePetted
	m.modeT = 0
	m.squash = 0.55
	m.spawnHearts(w, h, 3)
}

// Nap puts the pet to sleep on demand (the tray menu has a Nap item).
func (m *Model) Nap() {
	if m.Mode == ModeDrag || m.Mode == ModeFall {
		return
	}
	m.Mode = ModeSleep
	m.modeT = 0
	m.Vel = Point{}
}

// Drop hands the pet back to gravity after a drag, with the release velocity.
func (m *Model) Drop(v Point) {
	m.Mode = ModeFall
	m.Vel = Point{v.X * 0.35, v.Y * 0.35}
}

func (m *Model) spawnHearts(w, h int, n int) {
	for i := 0; i < n; i++ {
		m.hearts = append(m.hearts, Heart{
			X:     float64(w)*0.5 + (m.rnd.Float64()-0.5)*float64(w)*0.35,
			Y:     float64(h)*0.30 + (m.rnd.Float64()-0.5)*float64(h)*0.1,
			Life:  1,
			Drift: (m.rnd.Float64() - 0.5) * 30,
		})
	}
	if len(m.hearts) > 14 {
		m.hearts = m.hearts[len(m.hearts)-14:]
	}
}

// Update advances the pet by dt seconds.
func (m *Model) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	m.modeT += dt
	m.SetWork(in.Work)

	// Cursor speed, smoothed, in pixels per second.
	if !m.haveCur {
		m.lastCur = in.Cursor
		m.haveCur = true
	}
	moved := math.Hypot(in.Cursor.X-m.lastCur.X, in.Cursor.Y-m.lastCur.Y)
	spd := moved / dt
	m.curSpd = m.curSpd*0.7 + spd*0.3
	if moved > 2 {
		m.curIdle = 0
	} else {
		m.curIdle += dt
	}
	m.cursor = in.Cursor
	m.lastCur = in.Cursor

	// Blinking.
	m.blinkT -= dt
	if m.blinkT <= 0 {
		m.blinkT = 2.5 + m.rnd.Float64()*4
		m.blink = 1
	}
	if m.blink > 0 {
		m.blink -= dt * 6
		if m.blink < 0 {
			m.blink = 0
		}
	}

	// Hearts drift up and fade.
	keep := m.hearts[:0]
	for _, h := range m.hearts {
		h.Life -= dt * 0.8
		h.Y -= dt * 42
		h.X += h.Drift * dt
		if h.Life > 0 {
			keep = append(keep, h)
		}
	}
	m.hearts = keep

	dist := math.Hypot(in.Cursor.X-m.Pos.X, in.Cursor.Y-m.Pos.Y)

	if in.Drag {
		m.Mode = ModeDrag
		m.modeT = 0
		m.Vel = Point{}
		return
	}

	// Wake up when the cursor moves.
	if m.Mode == ModeSleep {
		if moved > 25 || in.Click {
			m.Mode = ModeIdle
			m.modeT = 0
		} else {
			m.Vel = Point{}
			return
		}
	}

	if in.Click {
		m.Pet(in.CanvasW, in.CanvasH)
	}

	switch m.Mode {
	case ModePetted:
		if m.modeT > 1.1 {
			m.Mode = ModeIdle
			m.modeT = 0
		}
	case ModeDizzy:
		if m.modeT > 1.2 {
			m.Mode = ModeIdle
			m.modeT = 0
		}
	case ModePounce:
		if m.modeT > 0.42 {
			m.Mode = ModePetted
			m.modeT = 0.4
			m.squash = 0.5
			m.spawnHearts(in.CanvasW, in.CanvasH, 1)
		}
	case ModeFall:
		m.Vel.Y += 2200 * dt
		m.Pos.X += m.Vel.X * dt
		m.Pos.Y += m.Vel.Y * dt
		if m.Pos.Y >= m.restY-6 {
			m.Pos.Y = m.restY - 6
			if m.Vel.Y > 260 {
				m.squash = math.Min(0.8, m.Vel.Y/1600)
				m.Vel.Y = -m.Vel.Y * 0.35
			} else {
				m.Vel = Point{}
				m.Mode = ModeIdle
				m.modeT = 0
				m.squash = 0.4
			}
		}
		m.clamp()
		return
	}

	// React to a cursor that races across the screen.
	if m.curSpd > 1400 && dist < 460 && m.Mode != ModeDizzy && m.Mode != ModePetted && m.Mode != ModePounce {
		m.Mode = ModeDizzy
		m.modeT = 0
	}

	// Fall asleep when nothing happens for a while.
	if m.curIdle > 40 && m.Mode != ModeDizzy && m.Mode != ModePounce && m.Mode != ModePetted && m.Mode != ModeFall {
		m.Mode = ModeSleep
		m.modeT = 0
	}

	// Movement: drift toward the cursor and keep a polite distance.
	if m.Follow && (m.Mode == ModeIdle || m.Mode == ModeChase) && dist > 62 && dist < 900 {
		m.Mode = ModeChase
		dirX := (in.Cursor.X - m.Pos.X) / dist
		dirY := (in.Cursor.Y - m.Pos.Y) / dist
		want := 70.0 + math.Min(180, dist*0.35)
		ax := dirX * want * 3
		ay := dirY * want * 3
		m.Vel.X += (ax - m.Vel.X) * math.Min(1, dt*6)
		m.Vel.Y += (ay - m.Vel.Y) * math.Min(1, dt*6)
		m.Pos.X += m.Vel.X * dt
		m.Pos.Y += m.Vel.Y * dt
		m.hop = math.Abs(math.Sin(m.t * 9))
	} else if m.Mode == ModeChase {
		m.Vel.X *= 0.85
		m.Vel.Y *= 0.85
		m.hop *= 0.8
		if dist <= 62 || dist >= 900 {
			m.Mode = ModeIdle
			m.modeT = 0
		}
	}

	// Pounce when the cursor rests nearby.
	if m.Follow && m.Mode == ModeIdle && m.curIdle > 0.75 && dist > 90 && dist < 430 {
		m.Mode = ModePounce
		m.modeT = 0
		m.Vel = Point{(in.Cursor.X - m.Pos.X) * 2.6, (in.Cursor.Y - m.Pos.Y) * 2.6}
		m.hop = 1
	}

	m.lean += (clamp((in.Cursor.X-m.Pos.X)/260, -1, 1) - m.lean) * math.Min(1, dt*6)
	m.squash *= 1 - math.Min(1, dt*7)

	m.clamp()
}

// clamp keeps the pet inside the work area, bouncing softly off the edges.
func (m *Model) clamp() {
	const pad = 30
	if m.Pos.X < m.work.X+pad {
		m.Pos.X = m.work.X + pad
		m.Vel.X = math.Abs(m.Vel.X) * 0.4
	}
	if m.Pos.X > m.work.X+m.work.W-pad {
		m.Pos.X = m.work.X + m.work.W - pad
		m.Vel.X = -math.Abs(m.Vel.X) * 0.4
	}
	top := m.work.Y + pad
	bottom := m.restY - 6
	if m.Pos.Y < top {
		m.Pos.Y = top
		m.Vel.Y = math.Abs(m.Vel.Y) * 0.3
	}
	if m.Pos.Y > bottom && m.Mode != ModeFall {
		m.Pos.Y = bottom
	}
}

// Pose builds the frame to draw.
func (m *Model) Pose() Pose {
	p := Pose{T: m.t, Lean: m.lean, Hearts: m.hearts}
	dist := math.Hypot(m.cursor.X-m.Pos.X, m.cursor.Y-m.Pos.Y)
	if dist > 1 {
		p.LookX = clamp((m.cursor.X-m.Pos.X)/300, -1, 1)
		p.LookY = clamp((m.cursor.Y-m.Pos.Y)/300, -1, 1)
	}
	switch m.Mode {
	case ModeSleep:
		p.Mood = MoodSleep
		p.Bob = math.Sin(m.t*1.2) * 1.2
		p.Zzz = clamp(m.modeT/1.5, 0, 1)
	case ModePetted:
		p.Mood = MoodHappy
		p.Bob = -math.Abs(math.Sin(m.modeT*10)) * 4
		p.MouthOpen = 1
	case ModeDizzy:
		p.Mood = MoodDizzy
		p.Bob = math.Sin(m.t*22) * 2
		p.Lean = math.Sin(m.t*13) * 0.5
	case ModePounce:
		p.Mood = MoodHappy
		p.Bob = -6
		p.Hop = 1
		p.Squash = 0.5
	case ModeDrag:
		p.Mood = MoodHappy
		p.Bob = math.Sin(m.t*7) * 2
		p.Hop = 0.8
	case ModeChase:
		p.Mood = MoodIdle
		p.Bob = -math.Abs(math.Sin(m.t*9)) * 3
		p.Hop = math.Abs(math.Sin(m.t * 9))
	default:
		p.Mood = MoodIdle
		p.Bob = math.Sin(m.t*1.9) * 1.6
		p.Hop = 0
	}
	if m.Mode == ModePounce {
		p.Bob += math.Sin(math.Min(1, m.modeT/0.42)*math.Pi) * 26
	}
	p.Squash += m.squash
	p.Blink = m.blink
	return p
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
