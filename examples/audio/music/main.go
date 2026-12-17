// Command music plays a music track from an Ogg Vorbis file. It plays the
// intro once and then repeats the rest, until you quit:
//
//	go run .                  # plays track.ogg
//	go run . -loop-start 0 song.ogg
//
// GameKit does not decode files. This program connects a pure-Go Ogg Vorbis
// decoder to audio.Stream, in ogg.go.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/bluescreen10/gamekit/audio"
	_ "github.com/bluescreen10/gamekit/audio/default"
)

const help = `Type a command and press Return:
  p  pause or continue
  r  restart from the start
  l  turn the loop on or off
  +  louder
  -  quieter
  q  quit`

func main() {
	loopStart := flag.Duration("loop-start", 2*time.Second, "time where the repeated part starts")
	flag.Parse()
	path := "track.ogg"
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}

	mixer, err := audio.New(nil)
	if err != nil {
		log.Fatal(err)
	}
	defer mixer.Close()

	music, err := startMusic(path, *loopStart, mixer)
	if err != nil {
		log.Fatal(err)
	}
	defer music.Close()

	fmt.Printf("Playing %s (%v) at %d Hz.\n%s\n", path, music.Duration().Round(time.Millisecond), mixer.SampleRate(), help)
	runCommands(music)
}

// startMusic opens a track and plays it in a loop that starts at loopStart.
func startMusic(path string, loopStart time.Duration, mixer *audio.Mixer) (*audio.Player, error) {
	stream, err := openOgg(path)
	if err != nil {
		return nil, err
	}
	music, err := mixer.NewPlayer(stream)
	if err != nil {
		return nil, err
	}
	if err := music.SetLoop(true); err != nil {
		music.Close()
		return nil, err
	}
	if err := music.SetLoopStart(loopStart); err != nil {
		music.Close()
		return nil, err
	}
	music.Play()
	return music, nil
}

// runCommands reads commands from the standard input until q or the end of
// the input.
func runCommands(music *audio.Player) {
	volume := float32(1)
	isLooping := true
	input := bufio.NewScanner(os.Stdin)

	for input.Scan() {
		switch strings.TrimSpace(input.Text()) {
		case "p":
			if music.IsPlaying() {
				music.Pause()
			} else {
				music.Play()
			}
		case "r":
			if err := music.Seek(0); err != nil {
				log.Print(err)
			}
			music.Play()
		case "l":
			isLooping = !isLooping
			if err := music.SetLoop(isLooping); err != nil {
				log.Print(err)
			}
		case "+":
			volume = min(1, volume+0.1)
			music.SetVolume(volume)
		case "-":
			volume = max(0, volume-0.1)
			music.SetVolume(volume)
		case "q":
			return
		default:
			fmt.Println(help)
			continue
		}
		printStatus(music, volume, isLooping)
	}
}

// printStatus prints the position and the settings of the Player.
func printStatus(music *audio.Player, volume float32, isLooping bool) {
	state := "paused"
	if music.IsPlaying() {
		state = "playing"
	}
	position := music.Position().Round(100 * time.Millisecond)
	fmt.Printf("%s at %v, volume %.0f%%, loop %v\n", state, position, volume*100, isLooping)
}
