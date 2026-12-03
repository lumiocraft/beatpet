# Changelog

## 1.5.2 - 2026-12-03

- Settings folder, startup entry and internal names no longer carry the Lumio prefix. Existing settings and the startup entry are copied once on first start (never overwritten, old copy left in place).

## 1.5.1

- Warm palette restyle: stage backgrounds, outlines, phones and note colors now use cream, coral, leaf, amber and warm browns (no blue, violet or cyan hues). Robot, Ghost, Bunny, Panda and Penguin fur tones warmed.
- The translucent beat-glow halo behind pets is removed (no glow per the design rule); the beat bar, captions and pet pulse still react to the music. The beat-intensity value is named BeatLevel in the source to match.
- Floor shadows are solid patches, skipped on the chroma-key and transparent stages.
- README images regenerated with the real renderer on a warm cream background (the demo GIF and pet sheet backgrounds were light lavender).

## 1.5.0

- Clean 360x640 portrait filming stage with pastel, dark, green-screen and transparent backgrounds.
- Optional beat captions and a music combo counter, reset after three seconds without a detected beat.
- Stage canvas tests; Windows CI now exercises the portrait overlay.


## 1.4.1

- Copy and validate crew selections so callers cannot corrupt active models.
- Bound preview renderer sizes and reject non-finite model inputs.
- Regression tests cover empty/invalid crews and invalid preview scales.


## 1.4.0

- Four response levels without changing system audio volume.
- Tray audio-meter status (connected, waiting, paused, demo).
- Reject non-finite audio readings and time deltas; regression tests check recovery.


## 1.3.0

- Reduced-motion option removes jumping, glow, rainbow cycling and confetti.
- Independent floating-hearts/notes toggle.
- Unit tests check reduced scenes preserve original poses.
- CI saves a real Windows desktop screenshot and test logs.


## 1.2.0

- Synthetic demo mode: enjoy the toy without speakers or an audio device.
- Bring the overlay back to the primary work area from the tray.
- Lower the timer rate while paused.
- Include full third-party license notices in release ZIPs.
- Expand Bloom Windows selftest to every mood.
- Correct the linked Go requirement to 1.26.6.


## 1.1.1

- Fix returning from hidden state when fullscreen hiding is switched off.
- Create the Windows startup key on fresh user profiles.
- Clamp command-line size and reject invalid saved sizes.
- Release Win32 surfaces and singleton handles cleanly; handle DIB creation failure.
- Reset audio timing after long sleep gaps.
- Windows selftest now covers all eight characters and all six styles.
- Correct the documented Go requirement.


## 1.1.0

- Three new pets: Penguin, Frog and Axolotl (8 pets now). The Trio crew picks the next pets in the list after your choice, so you get new combinations.

## 1.0.0

- First release: five pets (Cat, Bunny, Panda, Robot, Ghost), solo, duo or trio, six dances, beat and tempo detection, hides in full-screen games and videos, click-through option, tray menu.
