package main

import (
	"io"
	"os"

	"github.com/bluescreen10/gamekit/audio"
	"github.com/jfreymuth/oggvorbis"
)

// oggStream is a Stream that decodes an Ogg Vorbis file while it plays. The
// decoder gives float32 samples, so Read needs no conversion.
type oggStream struct {
	file    *os.File
	decoder *oggvorbis.Reader
}

// openOgg opens an Ogg Vorbis file for streaming.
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

// Seek moves to a frame, so that the Player can loop and seek. The decoder
// also counts its position in frames.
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

// Close closes the file. Player.Close calls it.
func (s *oggStream) Close() error {
	return s.file.Close()
}
