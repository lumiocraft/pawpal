package pet

import "image"

// FrameNoBackground renders one transparent frame of the pet on an existing
// canvas, for the desktop window.
func FrameNoBackground(c *Canvas, cr Critter, p Pose, size float64) *image.NRGBA {
	c.Clear()
	Draw(c, cr, p, size)
	return c.Downsample()
}

// Icon renders a small square pet portrait for the tray icon.
func Icon(px int, cr Critter) *image.NRGBA {
	c := NewCanvas(px, px, 3)
	Draw(c, cr, Pose{Mood: MoodIdle}, float64(px)*1.15)
	return c.Downsample()
}
