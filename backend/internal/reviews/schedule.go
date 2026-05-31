package reviews

import (
	"math"
	"time"
)

type Rating int

const (
	RatingAgain Rating = 1
	RatingHard  Rating = 2
	RatingGood  Rating = 3
	RatingEasy  Rating = 4

	minEase = 1.3
)

type CardState struct {
	EaseFactor   float64
	IntervalDays float64
	Repetitions  int
	Lapses       int
}

func Schedule(s CardState, rating Rating, now time.Time) CardState {
	switch rating {
	case RatingAgain:
		s.EaseFactor = math.Max(s.EaseFactor-0.20, minEase)
		s.IntervalDays = 1
		s.Repetitions = 0
		s.Lapses++
	case RatingHard:
		s.EaseFactor = math.Max(s.EaseFactor-0.15, minEase)
		if s.Repetitions == 0 {
			s.IntervalDays = 1
		} else {
			s.IntervalDays = math.Max(s.IntervalDays*1.2, 1)
		}
		s.Repetitions++
	case RatingGood:
		switch s.Repetitions {
		case 0:
			s.IntervalDays = 1
		case 1:
			s.IntervalDays = 6
		default:
			s.IntervalDays = s.IntervalDays * s.EaseFactor
		}
		s.Repetitions++
	case RatingEasy:
		s.EaseFactor += 0.15
		switch s.Repetitions {
		case 0:
			s.IntervalDays = 4
		default:
			s.IntervalDays = s.IntervalDays * s.EaseFactor * 1.3
		}
		s.Repetitions++
	}
	return s
}

func NextDueAt(s CardState, now time.Time) time.Time {
	hours := time.Duration(s.IntervalDays * 24 * float64(time.Hour))
	return now.Add(hours)
}
