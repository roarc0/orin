package reviews_test

import (
	"testing"
	"time"

	"github.com/roarc/orin/backend/internal/reviews"
)

func TestSchedule_AgainResetsCard(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 10, Repetitions: 5}
	result := reviews.Schedule(s, reviews.RatingAgain, now)
	if result.Repetitions != 0 {
		t.Errorf("want 0 repetitions, got %d", result.Repetitions)
	}
	if result.IntervalDays != 1 {
		t.Errorf("want interval 1, got %f", result.IntervalDays)
	}
	if result.EaseFactor >= 2.5 {
		t.Error("ease should decrease on Again")
	}
}

func TestSchedule_GoodFirstRep(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 1, Repetitions: 0}
	result := reviews.Schedule(s, reviews.RatingGood, now)
	if result.Repetitions != 1 {
		t.Errorf("want 1 repetition, got %d", result.Repetitions)
	}
	if result.IntervalDays != 1 {
		t.Errorf("want interval 1 for first good, got %f", result.IntervalDays)
	}
}

func TestSchedule_GoodSecondRep(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 1, Repetitions: 1}
	result := reviews.Schedule(s, reviews.RatingGood, now)
	if result.IntervalDays != 6 {
		t.Errorf("want interval 6 for second good, got %f", result.IntervalDays)
	}
}

func TestSchedule_EasyIncreasesEase(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 6, Repetitions: 2}
	result := reviews.Schedule(s, reviews.RatingEasy, now)
	if result.EaseFactor <= 2.5 {
		t.Error("ease should increase on Easy")
	}
}

func TestSchedule_EaseNeverBelowMinimum(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 1.31, IntervalDays: 1, Repetitions: 0}
	result := reviews.Schedule(s, reviews.RatingAgain, now)
	if result.EaseFactor < 1.3 {
		t.Errorf("ease must not go below 1.3, got %f", result.EaseFactor)
	}
}
