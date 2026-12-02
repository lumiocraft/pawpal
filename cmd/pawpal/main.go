// Command pawpal puts a tiny pet on your Windows desktop that follows
// your cursor, pounces when you stop moving, gets petted when you click it and
// naps when you leave it alone.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/pawpal/internal/pet"
)

var version = "dev"

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		scale       = flag.Float64("scale", 0, "size override (0.6 tiny, 0.8 small, 1 medium, 1.4 large)")
		charKey     = flag.String("char", "", "pet to start with (mochi, biscuit, pico, mallow, boo, jelly)")
		selftest    = flag.Bool("selftest", false, "run a short self-test of the renderer and state machine, then exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF and character sheet into assets/ and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("pawpal", version)
		return
	}

	if *makeGIF {
		if err := writeAssets("assets"); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/characters.png")
		return
	}

	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: renderer, model and overlay frames")
		return
	}

	if *scale != 0 && (*scale < 0.6 || *scale > 1.4) {
		fmt.Fprintln(os.Stderr, "pawpal: -scale must be between 0.6 and 1.4 (0 uses your saved size)")
		os.Exit(2)
	}

	opts := options{Scale: *scale, Char: *charKey}
	if err := runOverlay(version, opts); err != nil {
		fmt.Fprintln(os.Stderr, "pawpal:", err)
		os.Exit(1)
	}
}

type options struct {
	Scale float64
	Char  string
}

// writeAssets renders the README images. It runs anywhere, including CI on
// Linux, because it never touches a window.
func writeAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := pet.WriteDemoGIF(filepath.Join(dir, "demo.gif"), 0); err != nil {
		return err
	}
	return pet.WriteSheet(filepath.Join(dir, "characters.png"))
}

// selftestAll checks the parts that can be checked without a user watching:
// every critter renders, the state machine reacts to the cursor, and the
// canvas stays inside its bounds.
func selftestAll() error {
	for i := range pet.Critters {
		c := pet.NewCanvas(120, 120, 2)
		pet.Draw(c, pet.Critters[i], pet.Pose{Mood: pet.MoodHappy, MouthOpen: 1}, 100)
		img := c.Downsample()
		if img.Bounds().Dx() != 120 {
			return fmt.Errorf("critter %s rendered to %v", pet.Critters[i].Key, img.Bounds())
		}
	}
	m := pet.NewModel(1)
	m.SetWork(pet.Rect{X: 0, Y: 0, W: 1280, H: 720})
	m.Pos = pet.Point{X: 400, Y: 700}
	start := m.Pos
	for i := 0; i < 120; i++ {
		cur := pet.Point{X: 900, Y: 500}
		m.Update(1.0/30, pet.Input{Cursor: cur, Work: pet.Rect{X: 0, Y: 0, W: 1280, H: 720}, CanvasW: 240, CanvasH: 240})
	}
	if m.Pos.X <= start.X {
		return fmt.Errorf("pet did not chase the cursor: start %v now %v", start, m.Pos)
	}
	if m.Mode != pet.ModeChase && m.Mode != pet.ModeIdle && m.Mode != pet.ModePounce && m.Mode != pet.ModePetted {
		return fmt.Errorf("unexpected mode after chase: %v", m.Mode)
	}
	m.Nap()
	if m.Pose().Mood != pet.MoodSleep {
		return fmt.Errorf("nap did not put the pet to sleep")
	}
	if err := selftestOverlay(); err != nil {
		return err
	}
	return nil
}
