// Package tempo converts between musical tempo (BPM), note lengths and
// delay times, estimates tempo from tap timestamps, and converts playback
// speed to a pitch change in semitones.
//
// It is a small companion library to the free browser music tools at
// https://mixbeatly.com/.
package tempo

import (
	"errors"
	"math"
	"time"
)

// Note values, expressed as a fraction of a whole note.
const (
	Whole     = 1.0
	Half      = 1.0 / 2
	Quarter   = 1.0 / 4
	Eighth    = 1.0 / 8
	Sixteenth = 1.0 / 16
)

// ErrTooFewTaps is returned by FromTaps when fewer than two taps are given.
var ErrTooFewTaps = errors.New("tempo: need at least two taps")

// ErrUnorderedTaps is returned by FromTaps when the last tap is not after the first.
var ErrUnorderedTaps = errors.New("tempo: taps must be in increasing order")

// BeatDuration returns the length of one quarter-note beat at the given tempo.
// It returns 0 for a tempo of 0 or less.
func BeatDuration(bpm float64) time.Duration {
	if bpm <= 0 {
		return 0
	}
	return time.Duration(60 / bpm * float64(time.Second))
}

// NoteDuration returns the length of a note value (for example Eighth) at the
// given tempo. Set dotted for a dotted note (1.5x) and triplet for a triplet (2/3x).
// This is the number to type into a delay effect to keep echoes in time.
func NoteDuration(bpm, note float64, dotted, triplet bool) time.Duration {
	d := float64(BeatDuration(bpm)) * note * 4
	if dotted {
		d *= 1.5
	}
	if triplet {
		d *= 2.0 / 3
	}
	return time.Duration(math.Round(d))
}

// FromTaps estimates the tempo in BPM from a series of tap times, using the
// average interval between the first and last tap. More taps give a steadier result.
func FromTaps(taps []time.Time) (float64, error) {
	if len(taps) < 2 {
		return 0, ErrTooFewTaps
	}
	total := taps[len(taps)-1].Sub(taps[0])
	if total <= 0 {
		return 0, ErrUnorderedTaps
	}
	avg := total.Seconds() / float64(len(taps)-1)
	return 60 / avg, nil
}

// SpeedToSemitones returns the pitch change, in semitones, caused by playing
// audio at the given speed ratio without time-stretching. For example 0.85
// (85% speed, a typical "slowed" edit) gives about -2.81 semitones.
func SpeedToSemitones(speed float64) float64 {
	return 12 * math.Log2(speed)
}

// SemitonesToSpeed returns the playback speed ratio that shifts the pitch by
// n semitones. One semitone up is a speed of about 1.0595.
func SemitonesToSpeed(n float64) float64 {
	return math.Pow(2, n/12)
}
