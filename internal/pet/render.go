package pet

import "math"

// Kind selects the silhouette a critter is drawn with.
type Kind int

const (
	KindCat Kind = iota
	KindDog
	KindFrog
	KindBunny
	KindGhost
	KindSlime
)

// Critter is one selectable pet: a name plus the palette and silhouette used
// to draw it.
type Critter struct {
	Key       string
	Name      string
	Blurb     string
	Kind      Kind
	Body      Color
	Belly     Color
	Accent    Color
	Eye       Color
	HeadScale float64
}

// Critters lists every pet, in menu order. The first one is the default.
var Critters = []Critter{
	{
		Key: "mochi", Name: "Mochi", Blurb: "a cream cat with a very serious tail",
		Kind: KindCat, Body: RGB(0xF6D9B0), Belly: RGB(0xFFF3E2), Accent: RGB(0xE9A87C),
		Eye: RGB(0x3A2E2A), HeadScale: 1,
	},
	{
		Key: "biscuit", Name: "Biscuit", Blurb: "a golden puppy, all ears and tongue",
		Kind: KindDog, Body: RGB(0xE8B472), Belly: RGB(0xFBE7C8), Accent: RGB(0xB57A3C),
		Eye: RGB(0x33251C), HeadScale: 1.04,
	},
	{
		Key: "pico", Name: "Pico", Blurb: "a tiny frog with big opinions",
		Kind: KindFrog, Body: RGB(0x8FD16A), Belly: RGB(0xE4F6C8), Accent: RGB(0x5FA83F),
		Eye: RGB(0x24301F), HeadScale: 1.12,
	},
	{
		Key: "mallow", Name: "Mallow", Blurb: "a bunny that hops instead of walking",
		Kind: KindBunny, Body: RGB(0xF3EDF7), Belly: RGB(0xFFFDFF), Accent: RGB(0xF2B8D0),
		Eye: RGB(0x3B2C3C), HeadScale: 1,
	},
	{
		Key: "boo", Name: "Boo", Blurb: "a friendly ghost, floats a little",
		Kind: KindGhost, Body: RGB(0xE7E9FF), Belly: RGB(0xFFFFFF), Accent: RGB(0xB9BDF0),
		Eye: RGB(0x2E2F4A), HeadScale: 1,
	},
	{
		Key: "jelly", Name: "Jelly", Blurb: "a wobbling slime, no bones at all",
		Kind: KindSlime, Body: RGB(0x8FE3D9), Belly: RGB(0xD9FBF7), Accent: RGB(0x4FBDB2),
		Eye: RGB(0x1F3A38), HeadScale: 1,
	},
}

// CritterByKey returns the critter with that key, or the first one.
func CritterByKey(key string) Critter {
	for _, c := range Critters {
		if c.Key == key {
			return c
		}
	}
	return Critters[0]
}

// Mood is the expression drawn on the face.
type Mood int

const (
	MoodIdle Mood = iota
	MoodHappy
	MoodDizzy
	MoodSleep
)

// Heart is one floating heart particle, in canvas coordinates.
type Heart struct {
	X, Y  float64
	Life  float64 // 1 = fresh, 0 = gone
	Drift float64
}

// Pose is everything the renderer needs for one frame.
type Pose struct {
	T         float64
	Bob       float64
	Squash    float64 // -1 squashed flat, +1 stretched tall
	Lean      float64 // -1..1
	LookX     float64 // -1..1, pupil offset
	LookY     float64 // -1..1
	Blink     float64 // 0 open, 1 closed
	Mood      Mood
	Hop       float64 // 0..1, legs stretched
	MouthOpen float64 // 0..1
	Hearts    []Heart
	Zzz       float64 // 0..1, sleep bubble opacity
}

// Draw renders one critter pose onto the canvas. The pet stands on the
// ground line at y = H*0.84 with a body height of roughly size logical px.
func Draw(c *Canvas, cr Critter, p Pose, size float64) {
	cx := float64(c.W) / 2
	ground := float64(c.H) * 0.84
	u := size / 100 // unit: 1 == 1% of the pet's nominal height

	bodyR := 26 * u
	headR := 30 * u * cr.HeadScale
	bob := p.Bob * u
	hop := p.Hop * 12 * u
	feet := ground - hop + bob

	sx := 1 - 0.22*p.Squash
	sy := 1 + 0.18*p.Squash
	if cr.Kind == KindGhost || cr.Kind == KindSlime {
		sx = 1 - 0.16*p.Squash
		sy = 1 + 0.12*p.Squash
	}

	bodyCX := cx
	bodyCY := feet - bodyR*sy
	headCX := cx + p.Lean*7*u
	headCY := bodyCY - bodyR*0.62 - headR*0.72

	// Ground shadow.
	shadowW := bodyR * 1.15 * sx
	alpha := 0.16 * (1 - hop/(14*u))
	if alpha < 0.03 {
		alpha = 0.03
	}
	c.Ellipse(cx, ground+2*u, shadowW, 4.2*u, 0, Color{A: 1}.WithA(alpha).blend(0x000000))

	// Tail behind the body.
	if cr.Kind == KindCat || cr.Kind == KindDog {
		wag := math.Sin(p.T*3.1) * 0.5
		baseX := bodyCX - bodyR*0.85*sx
		baseY := bodyCY + bodyR*0.5
		tipX := baseX - 20*u - 5*u*wag
		tipY := baseY - 24*u - 5*u*wag
		pts := []Point{
			{baseX, baseY},
			{baseX - 12*u, baseY - 2*u - 2*u*wag},
			{baseX - 20*u - 3*u*wag, baseY - 12*u},
			{tipX, tipY},
		}
		c.Curve(pts, 9*u, cr.Body)
		c.Circle(tipX, tipY, 4.4*u, cr.Accent)
	}

	// Ghost and slime are one blob; everyone else has body plus head.
	if cr.Kind == KindGhost || cr.Kind == KindSlime {
		ry := bodyR * 1.45 * sy
		rx := bodyR * 1.6 * sx
		faceK := 1.42
		if cr.Kind == KindSlime {
			rx, ry = bodyR*1.75*sx, bodyR*1.22*sy
			faceK = 1.5
		}
		drawBlob(c, cr, p, cx, feet, rx, ry, u)
		headCX, headCY = cx+p.Lean*6*u, feet-ry*faceK
	} else {
		// Legs / feet.
		legY := feet - 2*u
		if cr.Kind == KindBunny {
			c.Ellipse(bodyCX-bodyR*0.45*sx, legY, 11*u, 6*u, 0, cr.Body)
			c.Ellipse(bodyCX+bodyR*0.45*sx, legY, 11*u, 6*u, 0, cr.Body)
		} else {
			c.Ellipse(bodyCX-bodyR*0.42*sx, legY, 8*u, 5*u, 0, cr.Body)
			c.Ellipse(bodyCX+bodyR*0.42*sx, legY, 8*u, 5*u, 0, cr.Body)
		}

		// Body.
		c.Ellipse(bodyCX, bodyCY, bodyR*sx, bodyR*sy, 0, cr.Body)
		c.Ellipse(bodyCX, bodyCY+bodyR*0.18*sy, bodyR*0.62*sx, bodyR*0.6*sy, 0, cr.Belly)

		// Little arms.
		armSwing := math.Sin(p.T*2.4) * 3 * u
		c.Ellipse(bodyCX-bodyR*0.92*sx, bodyCY+bodyR*0.1+armSwing, 6.5*u, 9*u, 0.35, cr.Body)
		c.Ellipse(bodyCX+bodyR*0.92*sx, bodyCY+bodyR*0.1-armSwing, 6.5*u, 9*u, -0.35, cr.Body)

		// Head.
		c.Circle(headCX, headCY, headR, cr.Body)
		if cr.Kind == KindFrog {
			c.Ellipse(headCX, headCY+headR*0.35, headR*0.86, headR*0.55, 0, cr.Belly)
		}
	}

	drawEars(c, cr, p, headCX, headCY, headR, u)
	drawFace(c, cr, p, headCX, headCY, headR, u)

	// Floating hearts.
	for _, h := range p.Hearts {
		drawHeart(c, h, 9*u)
	}
	if p.Zzz > 0.01 {
		drawZzz(c, headCX+headR*0.8, headCY-headR*0.7, p.T, p.Zzz, u)
	}
}

// drawBlob draws ghost/slime bodies with a wavy or round bottom.
func drawBlob(c *Canvas, cr Critter, p Pose, cx, feet, rx, ry, u float64) {
	cy := feet - ry
	if cr.Kind == KindGhost {
		// Round body with three soft waves along the bottom edge.
		bump := rx * 0.26
		c.Ellipse(cx, cy-bump*0.4, rx, ry, 0, cr.Body)
		for i := -1; i <= 1; i++ {
			wave := math.Sin(p.T*2.2+float64(i)*1.3) * 1.6 * u
			c.Circle(cx+float64(i)*rx*0.62, feet-bump*0.7+wave, bump, cr.Body)
		}
		c.Ellipse(cx, cy+ry*0.1, rx*0.58, ry*0.42, 0, cr.Belly)
		return
	}
	// Slime: a wide dome that wobbles.
	c.Ellipse(cx, cy, rx, ry, 0, cr.Body)
	c.Ellipse(cx, feet-3*u, rx*1.02, ry*0.18, 0, cr.Body)
	c.Ellipse(cx, cy+ry*0.22, rx*0.55, ry*0.4, 0, cr.Belly)
	// A couple of shine spots.
	c.Ellipse(cx-rx*0.45, cy-ry*0.45, rx*0.12, ry*0.09, -0.5, Color{A: 1}.WithA(0.55).blend(0xFFFFFF))
	c.Circle(cx+rx*0.5, cy-ry*0.2, rx*0.06, Color{A: 1}.WithA(0.4).blend(0xFFFFFF))
}

func drawEars(c *Canvas, cr Critter, p Pose, hx, hy, hr, u float64) {
	switch cr.Kind {
	case KindCat:
		tip := 17 * u
		for _, s := range []float64{-1, 1} {
			inner := hx + s*hr*0.04
			outer := hx + s*hr*0.95
			apex := hx + s*hr*0.66
			c.Poly([]Point{
				{inner, hy - hr*0.62},
				{outer, hy - hr*0.62},
				{apex, hy - hr - tip},
			}, cr.Body)
			c.Poly([]Point{
				{inner + s*hr*0.1, hy - hr*0.7},
				{outer - s*hr*0.1, hy - hr*0.7},
				{apex, hy - hr - tip*0.5},
			}, cr.Accent)
		}
	case KindDog:
		for _, s := range []float64{-1, 1} {
			swing := math.Sin(p.T*2.8+s) * 2 * u
			c.Ellipse(hx+s*hr*0.88, hy-hr*0.1+swing, hr*0.3, hr*0.58, s*0.35, cr.Accent)
		}
	case KindBunny:
		for _, s := range []float64{-1, 1} {
			swing := math.Sin(p.T*2.2+s) * 3 * u
			c.Ellipse(hx+s*hr*0.38, hy-hr*1.15+swing, hr*0.24, hr*0.62, s*0.12, cr.Body)
			c.Ellipse(hx+s*hr*0.38, hy-hr*1.15+swing, hr*0.12, hr*0.4, s*0.12, cr.Accent)
		}
	case KindFrog:
		// Eyes sit on top of the head, as frog eyes do.
		for _, s := range []float64{-1, 1} {
			c.Circle(hx+s*hr*0.52, hy-hr*0.72, hr*0.3, cr.Body)
		}
	}
}

func drawFace(c *Canvas, cr Critter, p Pose, hx, hy, hr, u float64) {
	eyeR := 5.2 * u * math.Max(0.8, hr/(30*u))
	eyeY := hy - hr*0.08
	eyeDX := hr * 0.36
	if cr.Kind == KindFrog {
		eyeY = hy - hr*0.72
		eyeR = 6.4 * u
		eyeDX = hr * 0.52
	}
	if cr.Kind == KindSlime {
		eyeR = 6.4 * u
		eyeDX = hr * 0.34
	}
	if cr.Kind == KindGhost {
		eyeR = 6 * u
		eyeDX = hr * 0.36
	}

	for _, s := range []float64{-1, 1} {
		ex := hx + s*eyeDX
		switch p.Mood {
		case MoodSleep:
			// Closed, contented arcs.
			c.Curve([]Point{{ex - eyeR, eyeY}, {ex, eyeY + eyeR*0.5}, {ex + eyeR, eyeY}}, 1.6*u, cr.Eye)
		case MoodDizzy:
			drawSpiral(c, ex, eyeY, eyeR*1.15, cr.Eye, u)
		case MoodHappy:
			// Happy closed eyes: little upward arcs.
			c.Curve([]Point{{ex - eyeR, eyeY + eyeR*0.35}, {ex, eyeY - eyeR*0.55}, {ex + eyeR, eyeY + eyeR*0.35}}, 1.8*u, cr.Eye)
		default:
			if p.Blink > 0.55 {
				c.Curve([]Point{{ex - eyeR, eyeY}, {ex, eyeY + eyeR*0.4}, {ex + eyeR, eyeY}}, 1.6*u, cr.Eye)
				continue
			}
			c.Ellipse(ex, eyeY, eyeR, eyeR*(1-0.6*p.Blink), 0, cr.Eye)
			// Pupil highlight.
			c.Circle(ex-p.LookX*eyeR*0.25+eyeR*0.3, eyeY-p.LookY*eyeR*0.25-eyeR*0.35, eyeR*0.3, Color{A: 1}.WithA(0.9).blend(0xFFFFFF))
			// Look direction: a soft glint that shifts with the cursor.
			c.Circle(ex+p.LookX*eyeR*0.45, eyeY+p.LookY*eyeR*0.45, eyeR*0.22, Color{A: 1}.WithA(0.5).blend(0xFFFFFF))
		}
	}

	// Cheeks.
	if p.Mood == MoodHappy || p.Mood == MoodIdle {
		for _, s := range []float64{-1, 1} {
			c.Ellipse(hx+s*hr*0.62, hy+hr*0.28, hr*0.16, hr*0.1, 0, cr.Accent.WithA(0.45))
		}
	}

	// Mouth.
	mouthY := hy + hr*0.34
	if cr.Kind == KindFrog {
		mouthY = hy + hr*0.12
	}
	switch {
	case p.Mood == MoodHappy || p.MouthOpen > 0.2:
		w := hr * 0.22
		h := hr * 0.16 * math.Max(p.MouthOpen, 0.5)
		c.Ellipse(hx, mouthY, w, h, 0, Color{A: 1}.WithA(0.85).blend(0x5A3B3B))
		if cr.Kind == KindDog {
			c.Ellipse(hx, mouthY+h*0.5, w*0.45, h*0.55, 0, RGB(0xF08080))
		}
	case p.Mood == MoodDizzy:
		c.Curve([]Point{{hx - hr*0.16, mouthY}, {hx, mouthY - hr*0.06}, {hx + hr*0.16, mouthY}}, 1.5*u, cr.Eye)
	case p.Mood == MoodSleep:
		c.Ellipse(hx, mouthY, hr*0.07, hr*0.05, 0, cr.Eye.WithA(0.7))
	default:
		// A small "w" mouth.
		c.Curve([]Point{
			{hx - hr*0.16, mouthY}, {hx - hr*0.08, mouthY + hr*0.06}, {hx, mouthY},
			{hx + hr*0.08, mouthY + hr*0.06}, {hx + hr*0.16, mouthY},
		}, 1.5*u, cr.Eye)
	}

	if cr.Kind == KindCat {
		for _, s := range []float64{-1, 1} {
			for i := 0; i < 2; i++ {
				y := mouthY - hr*0.1 + float64(i)*hr*0.14
				c.Stroke(hx+s*hr*0.72, y, hx+s*hr*1.12, y-1.5*u+float64(i)*2.5*u, 0.7*u, cr.Eye.WithA(0.3))
			}
		}
	}
}

func drawSpiral(c *Canvas, cx, cy, r float64, col Color, u float64) {
	pts := make([]Point, 0, 26)
	for i := 0; i < 26; i++ {
		a := float64(i) * 0.55
		rr := r * float64(i) / 26
		pts = append(pts, Point{cx + math.Cos(a)*rr, cy + math.Sin(a)*rr})
	}
	c.Curve(pts, 1.4*u, col)
}

func drawHeart(c *Canvas, h Heart, size float64) {
	scale := 0.6 + 0.4*h.Life
	s := size * scale
	x, y := h.X, h.Y
	col := RGB(0xFF6FA5).WithA(math.Min(1, h.Life*1.6))
	c.Circle(x-s*0.28, y-s*0.15, s*0.3, col)
	c.Circle(x+s*0.28, y-s*0.15, s*0.3, col)
	c.Poly([]Point{
		{x - s*0.56, y - s*0.05},
		{x + s*0.56, y - s*0.05},
		{x, y + s*0.72},
	}, col)
}

func drawZzz(c *Canvas, x, y, t, opacity, u float64) {
	for i := 0; i < 3; i++ {
		ph := math.Mod(t*0.6+float64(i)*0.33, 1)
		ox := x + float64(i)*7*u + ph*6*u
		oy := y - float64(i)*9*u - ph*10*u
		a := opacity * (1 - ph) * 0.9
		size := (3.5 + float64(i)*1.4) * u
		col := RGB(0x8FA8FF).WithA(a)
		c.Stroke(ox-size, oy-size, ox+size, oy-size, 1.2*u, col)
		c.Stroke(ox+size, oy-size, ox-size, oy+size, 1.2*u, col)
		c.Stroke(ox-size, oy+size, ox+size, oy+size, 1.2*u, col)
	}
}

// DrawCursor draws a small arrow pointer, used only in demo frames.
func DrawCursor(c *Canvas, x, y, size float64) {
	s := size
	outline := RGB(0x1E1B2E).WithA(0.9)
	white := RGB(0xFFFFFF)
	pts := []Point{
		{x, y}, {x, y + s*1.05}, {x + s*0.28, y + s*0.80}, {x + s*0.46, y + s*1.18},
		{x + s*0.62, y + s*1.10}, {x + s*0.44, y + s*0.72}, {x + s*0.78, y + s*0.69},
	}
	c.Poly(pts, outline)
	inner := make([]Point, len(pts))
	for i, p := range pts {
		inner[i] = Point{x + (p.X-x)*0.74 + s*0.13, y + (p.Y-y)*0.74 + s*0.10}
	}
	c.Poly(inner, white)
}

// blend is a tiny helper for tinting toward a hex color while keeping alpha.
func (c Color) blend(hex uint32) Color {
	o := RGB(hex)
	return Color{R: o.R, G: o.G, B: o.B, A: c.A}
}
