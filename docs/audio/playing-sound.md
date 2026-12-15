---
title: Playing sound
weight: 1
---

## The Mixer

A Mixer opens the output device and adds the sound of all its Players into
one output stream. Most programs create one Mixer when they start and close it
when they exit:

```go
mixer, err := audio.New(nil)
if err != nil {
	return err
}
defer mixer.Close()
```

`audio.New` opens the device at once. There is no separate initialization
step. `Config` changes three things:

- `Backend` selects a registered backend by name. Empty selects the default.
- `SampleRate` selects the rate of the output. Zero uses the native rate of the
  device, which avoids a conversion. `mixer.SampleRate()` returns the rate.
- `Latency` is the time from a change, such as `Play`, to its sound. Zero uses
  the default of the backend, about 30 ms. A lower value costs more CPU.

`mixer.SetVolume` sets a master volume from 0 to 1 for all Players. Call
`mixer.Suspend` when the application goes to the background, and
`mixer.Resume` when it returns. Players keep their state during a suspend.

## Sounds

A Sound holds decoded samples in memory. It never changes, so many Players can
play one Sound at the same time without copies. Decode effects once, when the
game loads, and keep the Sounds:

```go
jump := audio.NewSound(audio.Format{SampleRate: 44100, Channels: 1}, samples)
```

Samples are `float32` values from -1 to 1. Stereo samples are interleaved:
left, then right. `NewSound` uses the slice directly, so do not change it
after the call.

`audio.Load` reads a whole Stream into a Sound. Use it when a decoder gives a
Stream and the audio is short.

Memory is the limit: one minute of stereo audio at 48 kHz is about 23 MB. Play
long audio as a Stream instead.

## Playing a Sound

`mixer.Play` starts a new Player for a Sound and returns it:

```go
mixer.Play(jump)
```

Each call makes a new Player, so ten jumps in quick succession play ten
overlapping sounds. Play needs no cleanup. The Player stops at the end of the
Sound, and the garbage collector releases it.

Keep the returned Player to control the sound while it plays:

```go
engine := mixer.Play(engineSound)
engine.SetLoop(true)
engine.SetVolume(0.5)
```

## Players

A Player plays one Stream. Its methods are safe to call from any goroutine.

| Method | Effect |
| --- | --- |
| `Play` | Starts or continues. At the end of a seekable stream, starts again from the start. |
| `Pause` | Stops at the current position. |
| `Stop` | Stops and moves to the start. |
| `IsPlaying` | Reports whether the Player plays. False after the end. |
| `Seek`, `Position` | Moves to, and returns, a time from the start of the stream. |
| `Duration` | Returns the length of the stream, or 0 if it is not known. |
| `SetLoop`, `SetLoopStart` | Plays again from the loop start after the end. |
| `SetVolume` | Sets the volume, from 0 to 1. |
| `SetPan` | Sets the balance, from -1 for left only to 1 for right only. |
| `Close` | Stops the Player and closes its stream. |

`mixer.NewPlayer` makes a paused Player for any Stream. Call `Play` to start it
and `Close` when it is no longer needed.

A game polls `IsPlaying` in its update loop. A program that only plays a sound
and exits must wait for it, because the program ends the sound when it exits:

```go
player := mixer.Play(chime)
for player.IsPlaying() {
	time.Sleep(10 * time.Millisecond)
}
```

## Loops

Music often has an intro that plays once, then a section that repeats. Set the
start of the repeated section with `SetLoopStart`:

```go
music, err := mixer.NewPlayer(stream)
if err != nil {
	return err
}
music.SetLoop(true)
music.SetLoopStart(12 * time.Second)
music.Play()
```

Set the loop before `Play`. A loop needs a stream that can seek: a Sound always
can, and a Stream can if it implements `io.Seeker`. Otherwise, `SetLoop(true)`
and `Seek` return `audio.ErrNotSeekable`.

## Volume and output level

The Mixer adds the samples of all Players. Many loud sounds at once can go past
the range of -1 to 1, and the Mixer clips them, which sounds harsh. Give
effects a volume below 1 when many can play at the same time, or lower the
master volume.

## Tests and headless machines

The `audio/null` backend plays no sound. It uses the output at the speed of
real time, so Players end after the length of their streams:

```go
import (
	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/audio/null"
)

mixer, err := audio.New(&audio.Config{Backend: null.BackendName})
```

Use it in continuous integration, where machines usually have no audio
device.
