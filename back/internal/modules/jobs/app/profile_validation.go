package app

import (
	"fmt"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const (
	maxProfileEntries      = 40
	maxProfileTitleLength  = 200
	maxProfileBullets      = 8
	maxProfileBulletLength = 300
	maxProfileTechnologies = 20
	maxProfileTechLength   = 60
)

// normalizeProfile turns the answer of an extractor into the profile that is
// stored and evaluated. It does what the AI cannot be trusted with:
//
//   - the IDs (E1, E2, ...) are assigned here, in the order of the resume;
//   - an unknown kind becomes "other";
//   - dates are checked and the ones that make no sense are dropped;
//   - texts and lists are trimmed to a maximum size;
//   - an entry with nothing in it is dropped.
//
// It returns ErrResumeUnreadable when no entry is left.
func normalizeProfile(entries []domain.ProfileEntry, today time.Time) (*domain.ResumeProfile, error) {
	profile := &domain.ResumeProfile{
		Entries: make([]domain.ProfileEntry, 0, len(entries)),
	}

	for _, raw := range entries {
		entry := domain.ProfileEntry{
			Kind:         knownEntryKind(raw.Kind),
			Title:        truncate(raw.Title, maxProfileTitleLength),
			Organization: truncate(raw.Organization, maxProfileTitleLength),
			Start:        truncate(raw.Start, len("2006-01")),
			End:          truncate(raw.End, len("2006-01")),
			Current:      raw.Current,
			Bullets:      cleanItems(raw.Bullets, maxProfileBullets, maxProfileBulletLength),
			Technologies: cleanItems(raw.Technologies, maxProfileTechnologies, maxProfileTechLength),
		}

		if isEmptyEntry(entry) {
			continue
		}

		entry = entry.SanitizeDates(today)
		entry.ID = fmt.Sprintf("E%d", len(profile.Entries)+1)
		profile.Entries = append(profile.Entries, entry)

		if len(profile.Entries) == maxProfileEntries {
			break
		}
	}

	if len(profile.Entries) == 0 {
		return nil, ErrResumeUnreadable
	}

	return profile, nil
}

func isEmptyEntry(entry domain.ProfileEntry) bool {
	return entry.Title == "" && entry.Organization == "" && len(entry.Bullets) == 0 && len(entry.Technologies) == 0
}

func knownEntryKind(kind domain.EntryKind) domain.EntryKind {
	switch kind {
	case domain.EntryExperience,
		domain.EntryEducation,
		domain.EntryProject,
		domain.EntryCertification,
		domain.EntrySkills,
		domain.EntryLanguage:
		return kind
	default:
		return domain.EntryOther
	}
}
