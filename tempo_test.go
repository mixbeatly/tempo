package tempo

import (
	"math"
	"testing"
	"time"
)

func TestBeatDuration(t *testing.T) {
	if got := BeatDuration(120); got != 500*time.Millisecond {
		t.Fatalf("BeatDuration(120) = %v, want 500ms", got)
	}
	if got := BeatDuration(0); got != 0 {
		t.Fatalf("BeatDuration(0) = %v, want 0", got)
	}
}

func TestNoteDuration(t *testing.T) {
	cases := []struct {
		note            float64
		dotted, triplet bool
		want            time.Duration
	}{
		{Quarter, false, false, 500 * time.Millisecond},
		{Eighth, false, false, 250 * time.Millisecond},
		{Eighth, true, false, 375 * time.Millisecond},
		{Quarter, false, true, 333333333 * time.Nanosecond},
	}
	for _, c := range cases {
		if got := NoteDuration(120, c.note, c.dotted, c.triplet); got != c.want {
			t.Errorf("NoteDuration(120, %v, %v, %v) = %v, want %v", c.note, c.dotted, c.triplet, got, c.want)
		}
	}
}

func TestFromTaps(t *testing.T) {
	start := time.Now()
	taps := []time.Time{start, start.Add(500 * time.Millisecond), start.Add(time.Second)}
	bpm, err := FromTaps(taps)
	if err != nil || math.Abs(bpm-120) > 1e-9 {
		t.Fatalf("FromTaps = %v, %v; want 120", bpm, err)
	}
	if _, err := FromTaps(taps[:1]); err != ErrTooFewTaps {
		t.Fatalf("want ErrTooFewTaps, got %v", err)
	}
}

func TestSpeedSemitones(t *testing.T) {
	if got := SpeedToSemitones(2); math.Abs(got-12) > 1e-9 {
		t.Fatalf("SpeedToSemitones(2) = %v, want 12", got)
	}
	if got := SemitonesToSpeed(-12); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("SemitonesToSpeed(-12) = %v, want 0.5", got)
	}
	if got := SpeedToSemitones(0.85); math.Abs(got+2.8136) > 1e-3 {
		t.Fatalf("SpeedToSemitones(0.85) = %v, want about -2.81", got)
	}
}
