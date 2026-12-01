package domain

import (
	"math"

	"github.com/google/uuid"
)

type Scoring struct {
	OverallScore   float64
	MeetsMandatory bool
}

// CalculateScoring turns per-criterion ratings into the values used for ranking.
//
// OverallScore is the average of the points of each rating weighted by the
// criterion's importance, as a value between 0 and 100. MeetsMandatory is true
// when every mandatory criterion reaches MinMandatoryRating. A criterion
// without a rating counts as none.
func CalculateScoring(criteria []Criterion, ratings map[uuid.UUID]Rating) Scoring {
	var weighted float64
	var totalImportance float64
	meetsMandatory := true

	for _, criterion := range criteria {
		rating := ratings[criterion.ID]
		if !rating.Valid() {
			rating = RatingNone
		}

		weighted += float64(criterion.Importance) * rating.Points()
		totalImportance += float64(criterion.Importance)

		if criterion.Classification == ClassificationMandatory && !rating.AtLeast(MinMandatoryRating) {
			meetsMandatory = false
		}
	}

	if totalImportance == 0 {
		return Scoring{
			MeetsMandatory: meetsMandatory,
		}
	}

	return Scoring{
		OverallScore:   math.Round(weighted/totalImportance*10) / 10,
		MeetsMandatory: meetsMandatory,
	}
}
