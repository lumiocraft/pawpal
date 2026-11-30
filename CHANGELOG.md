# Changelog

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
