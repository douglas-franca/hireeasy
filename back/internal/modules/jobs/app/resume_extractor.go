package app

import (
	"context"
	"errors"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

// ErrResumeUnreadable means no entries could be taken from the resume, for
// example because the PDF is empty or has no readable content.
var ErrResumeUnreadable = errors.New("the resume could not be read")

// ResumeExtractor splits a resume PDF into the entries of a profile.
type ResumeExtractor interface {
	Extract(ctx context.Context, pdf []byte) (*ExtractionResult, error)
}

// ExtractionResult is the raw answer of an extractor. The entries have no IDs
// yet and the dates are unchecked: both are fixed by normalizeProfile.
type ExtractionResult struct {
	Entries []domain.ProfileEntry
	Model   string
}
