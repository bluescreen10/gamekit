# GameKit music

Plays a music track from an Ogg Vorbis file through the default audio backend.
The intro plays once, then the rest of the track repeats until you quit.

This example is a separate Go module, so that its decoder is not a dependency
of GameKit. Run it from this directory:

```sh
cd examples/audio/music
go run .                      # plays track.ogg
go run . -loop-start 0 my.ogg # loops a whole file of your own
```

Type a command and press Return:

| Command | Effect |
| --- | --- |
| `p` | Pause or continue |
| `r` | Restart from the start |
| `l` | Turn the loop on or off |
| `+`, `-` | Louder, quieter |
| `q` | Quit |

## What it shows

- `ogg.go` connects the pure-Go decoder
  [jfreymuth/oggvorbis](https://github.com/jfreymuth/oggvorbis) to
  `audio.Stream`. The file is decoded while it plays.
- `Seek` in frames, so that the Player can loop, seek, and know the duration.
- `Close`, so that `player.Close` closes the file.
- `SetLoop` and `SetLoopStart`, to play an intro once and repeat the rest.

## The track

`track.ogg` is 10 seconds of music: a 2-second intro and an 8-second part that
repeats. `maketrack.go` makes it from square, triangle, and noise waves, so it
has no third-party rights and has the license of GameKit. To make it again,
with FFmpeg installed:

```sh
go run maketrack.go
```
