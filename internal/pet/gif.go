package pet

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"os"
)

// Frame renders one demo frame with a soft card background. cursor, when not
// nil, is drawn as a pointer arrow so viewers can see what the pet reacts to.
// origin is the pet position that maps to the centre of the frame; pass nil to
// keep the pet centred.
func Frame(m *Model, w, h int, cursor, origin *Point) *image.NRGBA {
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xF8F5FF), func(x, y float64) bool { return true })
	// A soft floor.
	c.Ellipse(float64(w)/2, float64(h)*0.84+6, float64(w)*0.36, 9, 0, RGB(0xCFC4EA).WithA(0.35))

	ox, oy := 0.0, 0.0
	if origin != nil {
		ox, oy = m.Pos.X-origin.X, m.Pos.Y-origin.Y
	}
	// Draw the pet at the frame centre, shifted by how far it has moved.
	c.Ellipse(float64(w)/2+ox, float64(h)*0.84+oy+6, float64(w)*0.30, 9, 0, RGB(0xCFC4EA).WithA(0.35))
	Draw(c, Critters[m.Char], m.Pose(), 110)

	if cursor != nil {
		cx := float64(w)/2 + (cursor.X - origin.X)
		cy := float64(h)*0.84 + (cursor.Y - origin.Y)
		if cx > 6 && cx < float64(w)-14 && cy > 6 && cy < float64(h)-14 {
			DrawCursor(c, cx, cy, 20)
		}
	}
	return c.Downsample()
}

// WriteDemoGIF renders a short scripted clip: the pet notices the cursor,
// chases it, pounces, gets petted, gets dizzy, then naps.
func WriteDemoGIF(path string, charIndex int) error {
	const (
		w     = 320
		h     = 260
		fps   = 20
		ssize = 110
	)
	_ = ssize
	m := NewModel(7)
	m.SetChar(charIndex)
	m.SetWork(Rect{0, 0, w, h})
	m.Pos = Point{w / 2, h * 0.84}
	origin := m.Pos

	// Cursor path, in pet-relative screen coordinates.
	cursorAt := func(t float64) Point {
		base := Point{w / 2, h * 0.84}
		switch {
		case t < 1.4: // drifts in from the left
			return Point{base.X - 120 + t*40, base.Y - 70}
		case t < 2.4: // rests, the pet pounces
			return Point{base.X - 64, base.Y - 70}
		case t < 3.95: // a small happy wiggle
			return Point{base.X - 64 + math.Sin((t-2.4)*9)*5, base.Y - 70}
		case t < 4.1: // a quick flick to the right: the pet gets dizzy
			return Point{base.X - 64 + (t-3.95)*3200, base.Y - 70 + (t-3.95)*400}
		default: // gone quiet, the pet naps
			return Point{base.X + 100, base.Y - 40}
		}
	}

	napped := false
	var frames []*image.Paletted
	delay := 100 / fps
	total := 7.2
	for f := 0; f < int(total*fps); f++ {
		t := float64(f) / fps
		cur := cursorAt(t)
		in := Input{Cursor: cur, Work: Rect{0, 0, w, h}, CanvasW: w, CanvasH: h}
		if t > 2.75 && t < 2.85 {
			in.Click = true
		}
		m.Update(1.0/fps, in)
		if !napped && t > 5.9 {
			m.Nap()
			napped = true
		}
		img := Frame(m, w, h, &cur, &origin)
		pal := image.NewPaletted(img.Bounds(), palette.Plan9)
		draw.FloydSteinberg.Draw(pal, pal.Bounds(), img, image.Point{})
		frames = append(frames, pal)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = delay
	}
	return gif.EncodeAll(f, &gif.GIF{
		Image:     frames,
		Delay:     delays,
		LoopCount: 0,
		Config:    image.Config{ColorModel: color.Palette(palette.Plan9), Width: w, Height: h},
	})
}

// WriteSheet renders every critter in one row, for the README.
func WriteSheet(path string) error {
	cell := 150
	w := cell * len(Critters)
	h := 170
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFBF8FF), func(x, y float64) bool { return true })
	c.Ellipse(float64(w)/2, float64(h)*0.86, float64(w)*0.42, 8, 0, RGB(0xCFC4EA).WithA(0.35))
	for i, cr := range Critters {
		// Draw each critter into its own cell by offsetting the canvas origin.
		sub := NewCanvas(cell, h, 3)
		p := Pose{T: float64(i) * 1.7, Mood: MoodIdle}
		if i%2 == 1 {
			p.Mood = MoodHappy
			p.MouthOpen = 1
		}
		Draw(sub, cr, p, 96)
		img := sub.Downsample()
		blit(c, img, i*cell, 0)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Downsample())
}

// blit copies an NRGBA image into the canvas at (ox, oy), alpha blended.
func blit(c *Canvas, img *image.NRGBA, ox, oy int) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			o := img.PixOffset(x, y)
			a := float64(img.Pix[o+3]) / 255
			if a == 0 {
				continue
			}
			col := Color{
				R: float64(img.Pix[o]) / 255,
				G: float64(img.Pix[o+1]) / 255,
				B: float64(img.Pix[o+2]) / 255,
				A: a,
			}
			ss := c.SS
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (ox+x)*ss + sx
					py := (oy+y)*ss + sy
					if px < 0 || py < 0 || px >= c.W*ss || py >= c.H*ss {
						continue
					}
					c.blendAt(px, py, col, 1)
				}
			}
		}
	}
}
