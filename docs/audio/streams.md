---
title: Streams
weight: 2
---

A Stream makes samples when a Player asks for them. Decoded files, network
audio, and synthesizers are all Streams. The interface has two methods:

```go
type Stream interface {
	Format() audio.Format
	Read(samples []float32) (frames int, err error)
}
```

- `Format` returns the sample rate and the number of channels: 1 or 2. The
  format must not change.
- `Read` writes interleaved samples, from -1 to 1, and returns the number of
  **frames** that it wrote. A frame is one sample for each channel, so a stereo
  frame is two samples. The length of `samples` is always a multiple of the
  number of channels.
- At the end, `Read` returns `io.EOF`. It can return frames and `io.EOF` in the
  same call.

The Player converts the sample rate to the rate of the Mixer, and a mono stream
plays on both channels. A Stream does not have to match the device.

## Sound or Stream

| | Sound | Stream |
| --- | --- | --- |
| Holds | All the samples, in memory | A position in a source |
| Players at once | Any number | One |
| Length | Always known | Known, unknown, or endless |
| Memory | The whole audio | One buffer |
| CPU while it plays | A copy | Decoding or generating |
| Use for | Effects, UI sounds, short voice lines | Music, ambience, speech, synthesis |

`sound.Stream()` returns a new Stream over the samples of a Sound, with its own
position. `audio.Load(stream)` reads a Stream into a Sound.

## Seeking

A Stream that can move its position also implements `io.Seeker`, with offsets
in frames, not bytes:

```go
func (s *myStream) Seek(offset int64, whence int) (int64, error)
```

The Player uses it for `Seek`, `Stop`, loops, and `Duration`. It finds the
length with `Seek(0, io.SeekEnd)` once, when it is created. A Stream without
`io.Seeker` still plays, but `Seek` and `SetLoop(true)` return
`audio.ErrNotSeekable`, and `Duration` returns 0.

## Closing

If a Stream also implements `io.Closer`, `player.Close` closes it. A decoder
that owns a file can close the file there.

## Threads

A Player reads a Stream ahead of the output, in its own goroutine, about 100 ms
ahead. Because of that:

- `Read` can block, for example on a disk or a network. If it blocks too long,
  the Player is silent until samples arrive.
- The Player calls `Read` and `Seek` from one goroutine at a time, so a Stream
  does not have to be safe for concurrent use.
- Do not use the Stream from other code while a Player plays it.

A Player of a Sound reads the samples directly and has no goroutine.

A read error other than `io.EOF` ends the playback.

## A generated stream

A synthesizer implements `Read` and does not seek. This Stream plays a sine
tone for a number of frames:

```go
type sine struct {
	frequency float64
	frame     int
	lastFrame int
}

func (s *sine) Format() audio.Format {
	return audio.Format{SampleRate: 48000, Channels: 1}
}

func (s *sine) Read(samples []float32) (int, error) {
	frames := 0
	for frames < len(samples) && s.frame < s.lastFrame {
		phase := 2 * math.Pi * s.frequency * float64(s.frame) / 48000
		samples[frames] = float32(0.3 * math.Sin(phase))
		s.frame++
		frames++
	}
	if s.frame == s.lastFrame {
		return frames, io.EOF
	}
	return frames, nil
}
```

Play it with `mixer.NewPlayer(&sine{frequency: 440, lastFrame: 48000})`.

## Connecting a decoder

GameKit does not decode file formats. Use a Go decoder, such as a WAV, Ogg
Vorbis, or MP3 package, and connect it in one of two ways:

- For short audio, decode the whole file, convert the samples to `float32`,
  and make a Sound with `audio.NewSound`.
- For long audio, wrap the decoder in a Stream that converts the samples in
  `Read`. If the decoder can seek, add a `Seek` method that converts frames to
  the unit of the decoder.

The divisor for a signed integer sample of `n` bits is `1 << (n - 1)`.
[Playing music files](music-files.md) shows both ways, with complete code for
Ogg Vorbis.

## Effects

A Stream can wrap another Stream and change its samples. This makes simple
effects, such as a filter, a fade, or a change of volume over time. See
[Extending GameKit](../extending/_index.md#change-sound-with-a-stream) for an
example.
