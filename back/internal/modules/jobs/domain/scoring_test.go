package domain

import (
	"testing"

	"github.com/google/uuid"
)

func newCriterion(classification Classification, importance int) Criterion {
	return Criterion{
		ID:             uuid.New(),
		Classification: classification,
		Importance:     importance,
	}
}

func TestRatingPointsAndLevels(t *testing.T) {
	tests := map[Rating]struct {
		points float64
		level  int
	}{
		RatingNone:   {points: 0, level: 0},
		RatingWeak:   {points: 35, level: 1},
		RatingMedium: {points: 70, level: 2},
		RatingStrong: {points: 100, level: 3},
	}

	for rating, expected := range tests {
		if rating.Points() != expected.points || rating.Level() != expected.level {
			t.Errorf("%s: expected %v points at level %d, got %v and %d",
				rating, expected.points, expected.level, rating.Points(), rating.Level())
		}
		if !rating.Valid() {
			t.Errorf("%s should be valid", rating)
		}
	}

	if Rating("great").Valid() || Rating("").Valid() {
		t.Fatal("expected unknown ratings to be invalid")
	}
}

func TestRatingAtLeastAndCapAt(t *testing.T) {
	if !RatingMedium.AtLeast(RatingWeak) || RatingWeak.AtLeast(RatingMedium) || !RatingWeak.AtLeast(RatingWeak) {
		t.Fatal("unexpected AtLeast result")
	}

	if RatingStrong.CapAt(RatingMedium) != RatingMedium {
		t.Fatal("expected strong to be capped at medium")
	}
	if RatingWeak.CapAt(RatingMedium) != RatingWeak {
		t.Fatal("expected weak to stay weak")
	}
}

func TestCalculateScoringWeightsByImportance(t *testing.T) {
	important := newCriterion(ClassificationMandatory, 5)
	minor := newCriterion(ClassificationDesirable, 1)

	ratings := map[uuid.UUID]Rating{
		important.ID: RatingStrong,
		minor.ID:     RatingNone,
	}

	result := CalculateScoring([]Criterion{important, minor}, ratings)

	// (5*100 + 1*0) / 6 = 83.3
	if result.OverallScore != 83.3 {
		t.Fatalf("expected 83.3, got %v", result.OverallScore)
	}
	if !result.MeetsMandatory {
		t.Fatal("expected the mandatory criterion to be met")
	}
}

func TestCalculateScoringBounds(t *testing.T) {
	criterion := newCriterion(ClassificationDesirable, 3)
	criteria := []Criterion{criterion}

	best := CalculateScoring(criteria, map[uuid.UUID]Rating{criterion.ID: RatingStrong})
	if best.OverallScore != 100 {
		t.Fatalf("expected 100, got %v", best.OverallScore)
	}

	meets := CalculateScoring(criteria, map[uuid.UUID]Rating{criterion.ID: RatingMedium})
	if meets.OverallScore != 70 {
		t.Fatalf("expected a candidate that meets the criterion to get 70, got %v", meets.OverallScore)
	}

	worst := CalculateScoring(criteria, map[uuid.UUID]Rating{criterion.ID: RatingNone})
	if worst.OverallScore != 0 {
		t.Fatalf("expected 0, got %v", worst.OverallScore)
	}
}

func TestCalculateScoringMandatoryThreshold(t *testing.T) {
	mandatory := newCriterion(ClassificationMandatory, 1)
	desirable := newCriterion(ClassificationDesirable, 5)
	criteria := []Criterion{mandatory, desirable}

	tests := map[string]struct {
		rating   Rating
		expected bool
	}{
		"none":   {rating: RatingNone, expected: false},
		"weak":   {rating: RatingWeak, expected: true},
		"medium": {rating: RatingMedium, expected: true},
		"strong": {rating: RatingStrong, expected: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ratings := map[uuid.UUID]Rating{
				mandatory.ID: test.rating,
				desirable.ID: RatingStrong,
			}

			result := CalculateScoring(criteria, ratings)
			if result.MeetsMandatory != test.expected {
				t.Fatalf("expected meets mandatory %v, got %v", test.expected, result.MeetsMandatory)
			}
		})
	}
}

func TestCalculateScoringTreatsMissingOrInvalidRatingAsNone(t *testing.T) {
	mandatory := newCriterion(ClassificationMandatory, 2)

	missing := CalculateScoring([]Criterion{mandatory}, map[uuid.UUID]Rating{})
	if missing.OverallScore != 0 || missing.MeetsMandatory {
		t.Fatalf("expected a zero score that fails the mandatory criterion, got %+v", missing)
	}

	invalid := CalculateScoring([]Criterion{mandatory}, map[uuid.UUID]Rating{mandatory.ID: "great"})
	if invalid.OverallScore != 0 || invalid.MeetsMandatory {
		t.Fatalf("expected an invalid rating to count as none, got %+v", invalid)
	}
}

func TestCalculateScoringWithoutCriteria(t *testing.T) {
	result := CalculateScoring(nil, nil)
	if result.OverallScore != 0 {
		t.Fatalf("expected 0, got %v", result.OverallScore)
	}
}
