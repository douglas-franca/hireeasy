package domain

import (
	"sort"
	"time"
)

type EntryKind string

const (
	EntryExperience    EntryKind = "experience"
	EntryEducation     EntryKind = "education"
	EntryProject       EntryKind = "project"
	EntryCertification EntryKind = "certification"
	EntrySkills        EntryKind = "skills"
	EntryLanguage      EntryKind = "language"
	EntryOther         EntryKind = "other"
)

// monthLayout is the format of the dates of an entry, for example "2024-01".
const monthLayout = "2006-01"

// ProfileEntry is one piece of a resume: a job, a degree, a project, a list of
// skills and so on. It holds only what the resume states, and no personal data
// that identifies the candidate.
type ProfileEntry struct {
	ID           string    `json:"id"`
	Kind         EntryKind `json:"kind"`
	Title        string    `json:"title"`
	Organization string    `json:"organization"`
	// Start and End are months written as "YYYY-MM". They are empty when unknown.
	Start        string   `json:"start"`
	End          string   `json:"end"`
	Current      bool     `json:"current"`
	Bullets      []string `json:"bullets"`
	Technologies []string `json:"technologies"`
}

// ResumeProfile is a resume split into entries with stable IDs. The evaluation
// reads this and not the PDF, so every piece of evidence can be traced to an entry.
type ResumeProfile struct {
	Entries []ProfileEntry `json:"entries"`
}

// Entry returns the entry with the given ID.
func (p ResumeProfile) Entry(id string) (ProfileEntry, bool) {
	for _, entry := range p.Entries {
		if entry.ID == id {
			return entry, true
		}
	}

	return ProfileEntry{}, false
}

// SanitizeDates returns the entry with only the dates that can be trusted. The
// dates come from an AI model reading a PDF, so they are checked:
//
//   - a date that is not "YYYY-MM" is dropped;
//   - a "current" entry has no end;
//   - an entry that starts in the future, or ends before it starts, loses both dates;
//   - a job cannot end in the future, so its end is moved to the current month.
func (e ProfileEntry) SanitizeDates(today time.Time) ProfileEntry {
	currentMonth := today.Year()*12 + int(today.Month()) - 1

	start, hasStart := monthNumber(e.Start)
	end, hasEnd := monthNumber(e.End)

	if !hasStart {
		e.Start = ""
	}
	if !hasEnd {
		e.End = ""
	}
	if e.Current {
		e.End = ""
		hasEnd = false
	}

	if hasStart && start > currentMonth || hasStart && hasEnd && end < start {
		e.Start, e.End, e.Current = "", "", false

		return e
	}

	if e.Kind == EntryExperience && hasEnd && end > currentMonth {
		e.End = today.Format(monthLayout)
	}

	return e
}

// Months returns how many months the entry lasts, counting the first and the
// last month, with "current" ending today. It returns zero when the dates are
// missing, invalid or out of order.
func (e ProfileEntry) Months(today time.Time) int {
	start, end, known := e.period(today)
	if !known {
		return 0
	}

	return end - start + 1
}

// period returns the first and last month of the entry as month numbers.
func (e ProfileEntry) period(today time.Time) (start int, end int, known bool) {
	start, valid := monthNumber(e.Start)
	if !valid {
		return 0, 0, false
	}

	if e.Current {
		end = today.Year()*12 + int(today.Month()) - 1
	} else if end, valid = monthNumber(e.End); !valid {
		return 0, 0, false
	}

	if end < start {
		return 0, 0, false
	}

	return start, end, true
}

// MergedMonths returns how many months the entries cover together. Periods that
// overlap are counted once, so two jobs held at the same time do not add up.
func MergedMonths(entries []ProfileEntry, today time.Time) int {
	type period struct{ start, end int }

	periods := make([]period, 0, len(entries))
	for _, entry := range entries {
		if start, end, known := entry.period(today); known {
			periods = append(periods, period{start: start, end: end})
		}
	}

	sort.Slice(periods, func(i, j int) bool {
		return periods[i].start < periods[j].start
	})

	total := 0
	covered := -1 // last month already counted
	for _, p := range periods {
		first := p.start
		if first <= covered {
			first = covered + 1
		}
		if p.end >= first {
			total += p.end - first + 1
			covered = p.end
		}
	}

	return total
}

// ExperienceMonths returns how many months of professional experience the
// resume shows, without counting overlapping jobs twice.
func (p ResumeProfile) ExperienceMonths(today time.Time) int {
	return MergedMonths(p.entriesOfKind(EntryExperience), today)
}

func (p ResumeProfile) entriesOfKind(kind EntryKind) []ProfileEntry {
	entries := make([]ProfileEntry, 0, len(p.Entries))
	for _, entry := range p.Entries {
		if entry.Kind == kind {
			entries = append(entries, entry)
		}
	}

	return entries
}

// ValidMonth reports whether value is a month written as "YYYY-MM".
func ValidMonth(value string) bool {
	_, valid := monthNumber(value)

	return valid
}

func monthNumber(value string) (int, bool) {
	parsed, err := time.Parse(monthLayout, value)
	if err != nil {
		return 0, false
	}

	return parsed.Year()*12 + int(parsed.Month()) - 1, true
}
