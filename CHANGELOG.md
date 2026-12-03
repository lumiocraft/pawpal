# Changelog

## 1.0.3 - 2026-12-03

- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.0.2 - 2026-12-01

Colors only, no behavior change. Base is warm cream and charcoal; each critter keeps its own warm or green color.

- Ghost and bunny are warm off-white (they were pale periwinkle and lavender). The slime is amber instead of teal.
- Zzz marks are amber instead of periwinkle. Demo and sheet backgrounds, floor and cursor outline are warm cream and brown. The CI window backdrop is warm charcoal instead of navy.
- Highlight, ground shadow, cheeks, mouth and eye glints are flat opaque solid colors (the shadow shrinks when the pet hops instead of fading). Only the heart and Zzz fade out as they rise.
- The demo GIF uses a palette built from each frame. The old fixed web palette turned the background gray and added teal and magenta dither specks.
- README images are redrawn. The old "real screenshot" was taken on a navy backdrop and is removed until CI records a new one.

## 1.0.1 - 2026-11-30

- Fix: at the default size the pet was drawn as large as its window, so its head was cut off at the top. It is now drawn at 62% of the window and fits with room for the hop and pounce.

## 1.0.0 - 2026-11-30

First release.

- Six pets: Mochi (cat), Biscuit (puppy), Pico (frog), Mallow (bunny), Boo (ghost), Jelly (slime).
- Follows the cursor, keeps a polite distance, pounces when the cursor rests.
- Click to pet (hearts), drag and drop with gravity and bounce, dizzy after a fast flick, naps when you are away.
- Tray menu: pet, size, follow toggle, pause, nap, start with Windows, quit.
- Remembers pet, size and position between runs.
- Pure Go, no cgo, no third-party runtime, no network.
