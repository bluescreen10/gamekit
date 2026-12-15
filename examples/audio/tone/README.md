# GameKit tone

Plays generated sounds through the default audio backend, to check the output
by listening. It needs no audio files.

Run it:

```sh
go run ./examples/audio/tone
```

You hear, in order:

1. Three short beeps, one every 300 ms.
2. Two tones that overlap, a fifth apart.
3. A tone of 2 seconds that moves from the left to the right.

The program prints the sample rate of the output and exits after the last
tone. It runs on macOS, Windows, and Linux.

## What it shows

- A Mixer from `audio.New`, with the backend from `audio/default`.
- Sounds made from generated samples, with a short fade at each end so that
  they do not click.
- `mixer.Play`, with no cleanup, and the same Sound played many times.
- Two Players at the same time: the Mixer adds them.
- A Stream that generates a sine tone, played with `mixer.NewPlayer`.
- `SetPan` changed while the Player plays.
- A wait with `IsPlaying`, so that the program does not exit before the sound
  ends.
