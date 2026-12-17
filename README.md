# tempo

[![Go Reference](https://pkg.go.dev/badge/github.com/mixbeatly/tempo.svg)](https://pkg.go.dev/github.com/mixbeatly/tempo)

Small, dependency-free Go helpers for musical timing:

- beat and note lengths at any BPM (including dotted notes and triplets), handy for delay times
- tap-tempo estimation from a list of tap timestamps
- the speed-to-pitch math behind "slowed" and "sped up" edits

It is a companion to [Mixbeatly](https://mixbeatly.com/), a set of free music and audio tools that run in the browser.

## Install

```sh
go get github.com/mixbeatly/tempo
```

## Usage

```go
package main

import (
	"fmt"
	"time"

	"github.com/mixbeatly/tempo"
)

func main() {
	fmt.Println(tempo.BeatDuration(120))                               // 500ms
	fmt.Println(tempo.NoteDuration(120, tempo.Eighth, false, false))   // 250ms
	fmt.Println(tempo.NoteDuration(120, tempo.Eighth, true, false))    // 375ms (dotted eighth)
	fmt.Printf("%.2f\n", tempo.SpeedToSemitones(0.85))                 // -2.81
	fmt.Printf("%.4f\n", tempo.SemitonesToSpeed(1))                    // 1.0595

	now := time.Now()
	taps := []time.Time{now, now.Add(500 * time.Millisecond), now.Add(time.Second)}
	bpm, _ := tempo.FromTaps(taps)
	fmt.Printf("%.0f BPM\n", bpm) // 120 BPM
}
```

## Quick reference at 120 BPM

| Note | Straight | Dotted | Triplet |
| --- | --- | --- | --- |
| Quarter | 500 ms | 750 ms | 333 ms |
| Eighth | 250 ms | 375 ms | 167 ms |
| Sixteenth | 125 ms | 188 ms | 83 ms |

## No code needed?

The same calculations are available as free browser tools:

- [Metronome](https://mixbeatly.com/metronome/): a click track at any BPM
- [Tap tempo](https://mixbeatly.com/tap-tempo/): tap along to find the tempo of a song
- [BPM detector](https://mixbeatly.com/bpm-detector/): estimate the tempo of an audio file
- [Tempo changer](https://mixbeatly.com/tempo-changer/): change speed without changing key
- [Pitch shifter](https://mixbeatly.com/pitch-shifter/): change key without changing speed

## License

MIT. See [LICENSE](LICENSE).
