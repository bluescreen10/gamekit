---
title: Playing music files
weight: 3
---

GameKit does not decode audio files, so that the core library needs nothing
outside the Go standard library. To play a file, use a Go decoder and connect
it to an `audio.Stream`. This page shows how with Ogg Vorbis, the usual format
for game music: the files are small, the format has no license fees, and the
pure-Go decoder
[`github.com/jfreymuth/oggvorbis`](https://pkg.go.dev/github.com/jfreymuth/oggvorbis)
gives `float32` samples and needs no cgo. Other formats, such as WAV or MP3,
connect in the same way with their own decoders.

The complete program is the
[music example](https://github.com/bluescreen10/gamekit/tree/main/examples/audio/music).
GameKit made its track from generated waves, so you can use it with no rights
to clear.

```sh
cd examples/audio/music
go run .
```

The example has its own `go.mod`, so the decoder is a dependency of the
example and not of GameKit.

## Wrap the decoder in a Stream

Music is too long to keep in memory. Wrap the decoder in a type with the two
methods of `audio.Stream`. The Player then decodes the file while it plays,
about 100 ms ahead of the output.

```go
import (
	"io"
	"os"

	"github.com/bluescreen10/gamekit/audio"
	"github.com/jfreymuth/oggvorbis"
)

// oggStream is a Stream that decodes an Ogg Vorbis file while it plays.
type oggStream struct {
	file    *os.File
	decoder *oggvorbis.Reader
}

func openOgg(path string) (*oggStream, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	decoder, err := oggvorbis.NewReader(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	return &oggStream{file: file, decoder: decoder}, nil
}

func (s *oggStream) Format() audio.Format {
	return audio.Format{SampleRate: s.decoder.SampleRate(), Channels: s.decoder.Channels()}
}

// Read returns frames, but the decoder counts samples, so divide by the
// number of channels.
func (s *oggStream) Read(samples []float32) (int, error) {
	n, err := s.decoder.Read(samples)
	return n / s.decoder.Channels(), err
}
```

The decoder returns `io.EOF` at the end of the file. The Stream returns it
unchanged, and the Player stops.

### Add Seek for loops

A Player can loop, seek, and report a duration only if its Stream implements
`io.Seeker`. The offsets count frames, not bytes. The Ogg decoder also counts
frames, so `Seek` only converts `whence` to an absolute position:

```go
func (s *oggStream) Seek(offset int64, whence int) (int64, error) {
	target := offset
	switch whence {
	case io.SeekCurrent:
		target += s.decoder.Position()
	case io.SeekEnd:
		target += s.decoder.Length()
	}
	if err := s.decoder.SetPosition(target); err != nil {
		return 0, err
	}
	return target, nil
}
```

### Add Close to release the file

If the Stream implements `io.Closer`, `player.Close` closes it:

```go
func (s *oggStream) Close() error {
	return s.file.Close()
}
```

## Play the music

Make a Player for the Stream, set the loop, and start it:

```go
stream, err := openOgg("music.ogg")
if err != nil {
	return err
}
music, err := mixer.NewPlayer(stream)
if err != nil {
	return err
}
defer music.Close()

music.SetLoop(true)
music.SetLoopStart(2 * time.Second) // the intro plays once
music.Play()
```

The Player converts the sample rate of the file to the rate of the Mixer, so a
track at 24 kHz and an effect at 44.1 kHz play together with no extra work.

## Short audio: load into a Sound

For effects and other short audio, decode the whole file once, when the game
loads, and keep a Sound. Many Players can play one Sound at the same time.
`audio.Load` reads a Stream to its end. It does not close the Stream:

```go
func loadOgg(path string) (*audio.Sound, error) {
	stream, err := openOgg(path)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	return audio.Load(stream)
}
```

```go
explosion, err := loadOgg("explosion.ogg")
if err != nil {
	return err
}
mixer.Play(explosion)
```

## Load files from an embedded file system

A game that ships as one executable can embed its audio with `//go:embed` and
open it from the `embed.FS` in place of `os.Open`. The decoder needs an
`io.ReadSeeker` to seek. A file from an `embed.FS` implements `io.Seeker`, but
`Open` returns it as an `fs.File`, so assert the type:

```go
//go:embed music/*.ogg
var music embed.FS

file, err := music.Open("music/theme.ogg")
if err != nil {
	return err
}
decoder, err := oggvorbis.NewReader(file.(io.ReadSeeker))
```

Keep `file` in the Stream as an `io.Closer` to close it in `Close`.
