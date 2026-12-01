package domain

// Rating is how well a resume shows one criterion. It has four levels so the
// AI has fewer neighbouring notes to confuse, and each level has a clear test.
type Rating string

const (
	// RatingNone: no evidence in the resume.
	RatingNone Rating = "none"
	// RatingWeak: an indirect mention, or little or superficial experience.
	RatingWeak Rating = "weak"
	// RatingMedium: meets what the criterion asks, with clear evidence.
	RatingMedium Rating = "medium"
	// RatingStrong: clearly exceeds what the criterion asks, with strong evidence.
	RatingStrong Rating = "strong"
)

// MinMandatoryRating is the lowest rating that still counts as meeting a
// mandatory criterion.
const MinMandatoryRating = RatingWeak

var ratingLevels = map[Rating]int{
	RatingNone:   0,
	RatingWeak:   1,
	RatingMedium: 2,
	RatingStrong: 3,
}

var ratingPoints = map[Rating]float64{
	RatingNone:   0,
	RatingWeak:   35,
	RatingMedium: 70,
	RatingStrong: 100,
}

func (r Rating) Valid() bool {
	_, valid := ratingLevels[r]

	return valid
}

// Level is the rating as a number from 0 (none) to 3 (strong).
func (r Rating) Level() int {
	return ratingLevels[r]
}

// Points is how much of a criterion's weight the rating earns, from 0 to 100.
func (r Rating) Points() float64 {
	return ratingPoints[r]
}

// AtLeast reports whether r is as good as, or better than, minimum.
func (r Rating) AtLeast(minimum Rating) bool {
	return r.Level() >= minimum.Level()
}

// CapAt returns r, or limit when r is better than limit.
func (r Rating) CapAt(limit Rating) Rating {
	if r.Level() > limit.Level() {
		return limit
	}

	return r
}
