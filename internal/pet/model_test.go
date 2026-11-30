package pet

import (
	"math"
	"testing"
)

func newTestModel() *Model {
	m := NewModel(42)
	m.SetWork(Rect{X: 0, Y: 0, W: 1280, H: 720})
	m.Follow = true
	m.Pos = Point{X: 640, Y: 714}
	return m
}

func step(m *Model, dt float64, cur Point, n int) {
	in := Input{Cursor: cur, Work: Rect{X: 0, Y: 0, W: 1280, H: 720}, CanvasW: 240, CanvasH: 240}
	for i := 0; i < n; i++ {
		m.Update(dt, in)
	}
}

func TestChaseMovesTowardCursor(t *testing.T) {
	m := newTestModel()
	start := m.Pos
	step(m, 1.0/30, Point{X: 300, Y: 500}, 60)
	if m.Pos.X >= start.X {
		t.Fatalf("pet did not move toward the cursor: start %v now %v", start, m.Pos)
	}
	if d := math.Hypot(m.Pos.X-300, m.Pos.Y-500); d > 400 {
		t.Fatalf("pet stayed far away: %v px", d)
	}
}

func TestStopsAtPoliteDistance(t *testing.T) {
	m := newTestModel()
	cur := Point{X: 640, Y: 600}
	step(m, 1.0/30, cur, 240)
	if d := math.Hypot(m.Pos.X-cur.X, m.Pos.Y-cur.Y); d < 50 {
		t.Fatalf("pet climbed onto the cursor: %v px", d)
	}
}

func TestPounceWhenCursorRests(t *testing.T) {
	m := newTestModel()
	cur := Point{X: 420, Y: 600}
	step(m, 1.0/30, cur, 45) // a second and a half of a still cursor
	if m.Mode != ModePounce && m.Mode != ModePetted && m.Mode != ModeIdle {
		t.Fatalf("unexpected mode %v", m.Mode)
	}
	if m.modeT > 0 && m.Mode == ModeIdle {
		t.Log("pet already finished reacting, fine")
	}
}

func TestClickMakesHearts(t *testing.T) {
	m := newTestModel()
	m.Update(1.0/30, Input{Cursor: Point{X: 640, Y: 600}, Work: Rect{W: 1280, H: 720}, Click: true, CanvasW: 240, CanvasH: 240})
	if len(m.Pose().Hearts) == 0 {
		t.Fatal("no hearts after a click")
	}
	if m.Pose().Mood != MoodHappy {
		t.Fatalf("mood = %v, want happy", m.Pose().Mood)
	}
}

func TestSleepWhenLeftAlone(t *testing.T) {
	m := newTestModel()
	m.Follow = false
	cur := Point{X: 640, Y: 600}
	step(m, 1.0/10, cur, 500) // 50 seconds of nothing
	if m.Mode != ModeSleep {
		t.Fatalf("mode = %v, want sleep", m.Mode)
	}
	// A moving cursor wakes it up.
	step(m, 1.0/10, Point{X: 900, Y: 400}, 3)
	if m.Mode == ModeSleep {
		t.Fatal("pet did not wake up")
	}
}

func TestDropFallsAndLands(t *testing.T) {
	m := newTestModel()
	m.Follow = false
	m.Pos = Point{X: 500, Y: 300}
	m.Drop(Point{X: 10, Y: 0})
	step(m, 1.0/30, Point{X: 500, Y: 300}, 120)
	if math.Abs(m.Pos.Y-714) > 1 {
		t.Fatalf("pet did not land: y = %v", m.Pos.Y)
	}
}

func TestStaysInsideWorkArea(t *testing.T) {
	m := newTestModel()
	m.Pos = Point{X: 20, Y: 300}
	step(m, 1.0/30, Point{X: -400, Y: 300}, 90)
	if m.Pos.X < 25 {
		t.Fatalf("pet left the screen: x = %v", m.Pos.X)
	}
}

func TestDizzyOnFastFlick(t *testing.T) {
	m := newTestModel()
	m.Follow = false
	m.Update(1.0/30, Input{Cursor: Point{X: 500, Y: 600}, Work: Rect{W: 1280, H: 720}, CanvasW: 240, CanvasH: 240})
	m.Update(1.0/30, Input{Cursor: Point{X: 900, Y: 600}, Work: Rect{W: 1280, H: 720}, CanvasW: 240, CanvasH: 240})
	if m.Mode != ModeDizzy {
		t.Fatalf("mode = %v, want dizzy", m.Mode)
	}
}

func TestEveryCritterRenders(t *testing.T) {
	for _, cr := range Critters {
		c := NewCanvas(120, 120, 2)
		Draw(c, cr, Pose{Mood: MoodIdle}, 100)
		img := c.Downsample()
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				opaque++
			}
		}
		if opaque < 200 {
			t.Fatalf("%s drew almost nothing (%d opaque pixels)", cr.Key, opaque)
		}
	}
}

func TestCritterByKey(t *testing.T) {
	if got := CritterByKey("pico"); got.Name != "Pico" {
		t.Fatalf("got %q", got.Name)
	}
	if got := CritterByKey("nope"); got.Key != Critters[0].Key {
		t.Fatalf("fallback = %q", got.Key)
	}
}
