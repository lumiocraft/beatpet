<p align="center">
  <img src="assets/demo.gif" alt="BeatPet: cute pets dancing to music" width="420">
</p>

<h1 align="center">BeatPet</h1>

<p align="center"><a href="https://github.com/lumiocraft/beatpet/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/beatpet/actions/workflows/ci.yml/badge.svg" alt="CI"></a> <a href="https://github.com/lumiocraft/beatpet/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/beatpet?color=555555" alt="Release"></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-2ea44f.svg" alt="License: MIT"></a></p>

<p align="center">
  Cute little pets that dance to whatever music you are playing.<br>
  Eight characters, a band of up to three, six dances. Light on CPU, no account, no network. Windows 10 and 11. Free and open source (MIT).
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#use-it">Use it</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---

## What it does

- Play any music (Spotify, YouTube, a game, anything that comes out of your speakers). The pet puts on its headphones and dances on the beat.
- It finds the tempo by itself and stays in time. Hits and drops make it jump higher and spit out hearts and notes.
- Stop the music and the pet calms down, then falls asleep. Start again and it wakes up and dances.
- Pick your pet: **Cat, Bunny, Panda, Robot, Ghost, Penguin, Frog, Axolotl**. Pick **Solo, Duo or Trio** for a little band where everyone does a different move.
- Six dances: **Bounce, Sway, Wave, Spin, Headbang, Disco**, or "Surprise me" to switch every 16 beats.
- Click a pet to make it cheer. Drag it anywhere. It remembers where you left it.

<p align="center"><img src="assets/pets.png" alt="Cat, Bunny, Panda, Robot, Ghost, Penguin, Frog and Axolotl" width="760"></p>

## Made to stay out of your way

Desktop pets are often loved and then closed because they cover games, videos and work. BeatPet fixes the usual problems:

- **Hides by itself in full-screen games, videos and presentations** and comes back when you leave them (menu: "Hide in full-screen games and videos", on by default).
- **Click-through mode**: the pets ignore the mouse completely, so they can never block a click.
- **Pause** from the tray menu, or **Quit** any time.
- Tiny, Small, Medium and Large sizes.
- Idle cost is close to zero: it checks the volume about 10 times a second when nothing plays, and 60 times a second while dancing.
- No machine learning models, no big downloads. The exe is about 3 MB.

## Install

1. Open the [latest release](../../releases/latest) and download `beatpet-1.5.2-windows-amd64.zip`.
2. Unzip it anywhere and double-click `beatpet.exe`.
3. The pet appears at the bottom right and a small cat icon appears in the tray.

No installer, no admin rights, no background services, no network access.

> Windows SmartScreen may say "Windows protected your PC" because the file is new and not code-signed. Choose **More info**, then **Run anyway**. Or [build it yourself](#build-it-yourself).

## Use it

| Action | What happens |
| --- | --- |
| Play music | The pets dance |
| Click a pet | It cheers |
| Drag a pet | Moves it, position is saved |
| Right-click a pet or the tray icon | Menu: Pause, Pet, Crew, Dance, Size, Hide in full-screen, Click-through, Start with Windows, Quit |

Command line (all optional): `beatpet.exe --scale 1.4` picks a size for this run, `--export-gif x.gif` writes a demo animation, `--export-sheet x.png` writes a picture of all pets, `--version` prints the version.

Settings live in `%AppData%\BeatPet\config.json`.

## Privacy

BeatPet does **not** record or analyse your audio. It asks Windows for one number, the current peak volume of your default speakers (the Windows audio meter, `IAudioMeterInformation`), and turns the ups and downs of that number into beats. It never reads the sound itself and never opens a microphone. There is no network code in the app. The audio code is in [`internal/overlay/audio_windows.go`](internal/overlay/audio_windows.go) and the beat finder is in [`internal/beat/detector.go`](internal/beat/detector.go).

## How the beat detection works

Peak volume is sampled at 60 Hz. A fast and a slow smoothing of it are compared: when the fast one jumps clearly above the slow one, that is a beat. Gaps between beats are folded into 70 to 170 BPM and the most common one wins, so one stray hit does not break the tempo. Between beats the dance keeps going at that tempo and each new beat nudges it back into phase. It works best on music with a clear pulse (pop, dance, hip hop, rock). Soft ambient music gives a calm sway instead of a strong beat. Everything is covered by unit tests in `internal/beat`.

Because it measures the output level, a very low system volume gives a weak signal. Turn the music up a little if the pet looks sleepy.

## Testing and honest limits

- Unit tests cover tempo lock at 80 to 140 BPM, silence, steady tones, and every pet and dance.
- CI runs `beatpet.exe --selftest` on a real Windows runner: it opens the real transparent window, feeds it a synthetic beat, cycles every pet, a trio and a dance, and checks that pixels were painted.
- The runner has no speakers, so the live audio meter has been exercised only on paper and in the self-test log, not with real music on a real PC with several monitors. If something is off on your machine, please open an issue.
- The pictures in this README are drawn by the same renderer the app uses, not screen captures.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.26.6 or newer.

```
go test ./internal/...
sh build.sh          # Linux, macOS, Git Bash
./build.ps1          # Windows PowerShell
```

The result is `dist/beatpet-1.5.2-windows-amd64.zip`. Pure Go, no cgo.

## Upgrading from an older version

Versions before this rename kept their settings in `%AppData%\Lumio\BeatPet` and a startup entry named `LumioBeatPet`. On first start the settings are copied to `%AppData%\BeatPet` and the startup entry is copied to `BeatPet`. Nothing is overwritten and the old settings folder is left in place, so you can delete it once you are happy.

## License

MIT, see [LICENSE](LICENSE). The pets and the code are original; see [NOTICE.md](NOTICE.md).

## Demo mode and lost windows

Use **Demo mode** in the tray menu for a synthetic rhythm with no audio device. It does not listen to speakers in this mode. Pause still stops the audio meter and drops the update rate. The animation continues toward its quiet/resting pose, rather than freezing a frame.

**Bring back to this screen** restores the toy to the primary work area if a monitor was disconnected or it went off-screen. Switch click-through off through the tray if you want to drag it again. These controls do not change your audio settings.

## A quieter toy

**Reduced motion** removes jumping and confetti, and makes the remaining movement small. It keeps facial expressions and reacts to music without big hops. **Floating hearts and notes** can also be switched off on its own. Reduced motion takes precedence over that toggle. This is not a promise of zero motion or an OS accessibility certification.

CI uploads a real Windows desktop screenshot and selftest logs as `windows-overlay-check`, alongside checking that the window renders. A CI screenshot is not manual testing on your particular monitor or audio device.

## Response level and audio status

The tray menu shows whether the speaker meter is connected, paused, waiting for a device, or in demo mode. If your output is quiet, try **Response level > Boosted** or **Extra**. **Gentle** damps the input. This only changes the toy's internal response, never system volume, audio routing or microphone access. It is not a musical beat tracker: dense or irregular music can still give half/double tempo or missed beats.

## Film a music streak

Open **Portrait filming stage (9:16)** in the tray menu. Choose pastel, dark, green-screen or transparent, then capture the 360x640 window with your screen recorder or camera. The stage has no buttons, title bar or tray icon inside it. Right-click or use the system tray for controls outside the shot. It does not record or upload video. Transparent capture depends on your recording app; use green-screen/chroma key when it cannot capture window alpha.

The optional captions switch between VIBE CHECK, BEAT DROP and QUIET VIBES. The combo counts detected beats and resets after three seconds without a detected beat, not a daily streak or a scoring guarantee. Choose a different character/plant, dance/mood or crew for a different look. Demo mode is available if you want to test framing before playing music.

---

Made by Lumiocraft - https://github.com/lumiocraft
