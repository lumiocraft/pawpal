<p align="center">
  <img src="assets/demo.gif" alt="Lumio PawPal: a small cat chases the cursor, pounces, gets petted and naps" width="360">
</p>

<h1 align="center">Lumio PawPal</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-pawpal/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-pawpal/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-pawpal/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-pawpal?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-pawpal?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011-555555" alt="Platform">
</p>

<p align="center">
  A tiny pet that lives on your Windows desktop.<br>
  It follows your cursor, pounces when you stop moving, melts when you click it, and naps when you leave it alone.<br>
  One 2.5 MB exe. No Java, no installer, no account, no network.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#the-pets">The pets</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---


## Real screenshot

The running window itself, not a mock-up: this is the pixel buffer the app hands to Windows, saved by the CI run on a Windows runner. The window is transparent, so it is shown on a plain dark backdrop.

<p align="center"><img src="assets/real-window.png" alt="Real screenshot of lumio-pawpal from the Windows CI runner"></p>

## What it does

- **Follows your cursor.** Move the mouse and it trots after you, hopping a little, then stops at a polite distance instead of sitting on your pointer.
- **Pounces.** Leave the cursor still for a moment and it launches itself at it, lands, and looks very pleased.
- **Likes being petted.** Click it and it squishes, closes its eyes and throws hearts. Drag it anywhere and it dangles; let go and it falls, bounces, and gets up.
- **Gets dizzy.** Flick the cursor across the screen too fast and it wobbles with spiral eyes for a second.
- **Naps.** After 40 seconds of a still cursor it curls up with floating Zs. Move the mouse and it wakes.
- **Stays out of the way.** It floats above your windows, never takes focus, and clicks pass straight through the empty space around it.

<p align="center"><img src="assets/characters.png" alt="Mochi the cat, Biscuit the puppy, Pico the frog, Mallow the bunny, Boo the ghost and Jelly the slime" width="820"></p>

## The pets

| Pet | What it is |
|---|---|
| **Mochi** | a cream cat with a very serious tail (default) |
| **Biscuit** | a golden puppy, all ears and tongue |
| **Pico** | a tiny frog with big opinions |
| **Mallow** | a bunny that hops instead of walking |
| **Boo** | a friendly ghost, floats a little |
| **Jelly** | a wobbling slime, no bones at all |

Right-click the tray icon and pick **Pet** to switch, **Size** for Tiny / Small / Medium / Large, and **Follow the cursor** if you would rather it stayed put and just napped.

## Install

1. Open the [latest release](../../releases/latest) and download `lumio-pawpal-1.0.1-windows-amd64.zip` (`arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `lumio-pawpal.exe`.
3. A pet appears near the bottom right and a little icon appears in the tray.

No installer, no admin rights, no background service, no account. Delete the folder to remove it (use **Quit** in the tray menu first, and turn off **Start with Windows** if you enabled it).

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed (signing costs money this project does not have). Choose **More info**, then **Run anyway**. You can also [build it yourself](#build-it-yourself) in a few seconds and read every line first.

Every release has a `SHA256SUMS.txt`. To check your download, run `Get-FileHash lumio-pawpal-1.0.1-windows-amd64.zip` in PowerShell and compare it with the matching line.

## Use

| Action | What happens |
|---|---|
| Move the mouse | the pet follows, at its own pace |
| Leave the cursor still | it pounces at it |
| Click the pet | it gets petted and throws hearts |
| Drag the pet | it dangles from your cursor; drop it and it falls and bounces |
| Right-click the tray icon | Pet, Size, Follow the cursor, Pause, Nap, Start with Windows, Quit |
| Double-click nothing | nothing, it is a pet, not a widget |

## Privacy

- **No network code at all.** The exe makes no connections and sends nothing anywhere.
- **No keyboard hook.** It never reads what you type. It asks Windows where the cursor is, 30 times a second, and that is the only input it sees.
- **No screen capture.** It cannot see your windows or your screen contents.
- **One config file**, `%AppData%\Lumio\PawPal\config.json`, holding the pet you picked, its size, whether it follows the cursor and where you last dropped it.

That is why the download is small and why antivirus tools should stay quiet about it.

## Why another desktop pet?

We looked at what people complain about with the classics (Shimeji, Shijima, VPet, Mate Engine) before writing this:

- **Java.** The most common support question in the Shimeji community is "it says I don't have Java". PawPal is a single native exe with nothing to install.
- **Weight.** A screen full of Java-rendered mascots shows up in Task Manager. PawPal draws about 200 x 200 pixels into one small layered window and uses a few MB of RAM.
- **Looks.** Old sprite packs are PNG-only and blur on high-DPI screens. Everything here is drawn in code at your DPI, so it stays sharp at any size.
- **They just sit there.** Most desktop pets wander and ignore you. This one reacts to the thing you do most: moving the mouse.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-pawpal.git
cd lumio-pawpal
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o lumio-pawpal.exe ./cmd/lumio-pawpal
```

On Windows, `.\build.ps1` builds both architectures and a zip. `go run ./cmd/lumio-pawpal --gif` regenerates the README images on any OS (no window needed).

## How it works

- The pet is drawn by a small software renderer (`internal/pet`) into a 32-bit buffer: ellipses, rounded shapes and curves, anti-aliased by supersampling 2x. It is original art drawn in code, no image assets.
- The window is a transparent layered Win32 window (`internal/overlay`): per-pixel alpha, always on top, never focused, and fully transparent pixels let clicks through.
- The brain is separate from Windows and has no GUI code: `internal/pet/model.go` turns cursor movement into chasing, pouncing, petting, dizziness and sleeping. That is what the unit tests cover.
- Frames are only pushed when the picture actually changes, and the timer drops to 15 fps while the pet sleeps.
- Written in plain Go with direct Win32 calls via `golang.org/x/sys/windows`: no cgo, no GUI toolkit, no web view.

## Known limits

- Windows 10 and 11 only. The pet lives on the primary monitor's work area.
- Not code-signed, so SmartScreen warns the first time. That is expected for a free unsigned exe.
- Nobody has watched it on a real desktop yet: it is tested by unit tests and by a real Windows runner in CI (`--selftest` builds the window and draws 180 frames), not by human eyes on a physical PC. If something looks off, please open an issue with your Windows version.
- The pet is always on top. If that bothers you in a full-screen game, use **Pause** or quit it.

## License

MIT, see [LICENSE](LICENSE). The pets are original art drawn in code by this project.

<p align="center">
  Made by <b>Lumio</b>: small, cute things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
