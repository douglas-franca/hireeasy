package domain

import (
	"testing"
	"time"
)

var today = time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

func job(start, end string) ProfileEntry {
	return ProfileEntry{Kind: EntryExperience, Start: start, End: end}
}

func TestEntryMonthsCountsFirstAndLastMonth(t *testing.T) {
	tests := map[string]struct {
		entry    ProfileEntry
		expected int
	}{
		"closed period":         {entry: job("2021-09", "2024-11"), expected: 39},
		"a single month":        {entry: job("2024-05", "2024-05"), expected: 1},
		"a full year":           {entry: job("2024-01", "2024-12"), expected: 12},
		"current until today":   {entry: ProfileEntry{Start: "2024-01", Current: true}, expected: 36},
		"missing start":         {entry: job("", "2024-11"), expected: 0},
		"missing end":           {entry: job("2024-01", ""), expected: 0},
		"invalid start":         {entry: job("01/2024", "2024-11"), expected: 0},
		"end before start":      {entry: job("2024-11", "2024-01"), expected: 0},
		"current without start": {entry: ProfileEntry{Current: true}, expected: 0},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := test.entry.Months(today); got != test.expected {
				t.Fatalf("expected %d months, got %d", test.expected, got)
			}
		})
	}
}

func TestMergedMonthsCountsOverlappingPeriodsOnce(t *testing.T) {
	tests := map[string]struct {
		entries  []ProfileEntry
		expected int
	}{
		"nothing": {entries: nil, expected: 0},
		"separate periods add up": {
			entries:  []ProfileEntry{job("2020-01", "2020-12"), job("2022-01", "2022-06")},
			expected: 18,
		},
		"touching periods": {
			entries:  []ProfileEntry{job("2020-01", "2020-06"), job("2020-07", "2020-12")},
			expected: 12,
		},
		"overlapping periods": {
			entries:  []ProfileEntry{job("2020-01", "2020-12"), job("2020-06", "2021-06")},
			expected: 18,
		},
		"one inside another": {
			entries:  []ProfileEntry{job("2020-01", "2022-12"), job("2021-03", "2021-08")},
			expected: 36,
		},
		"out of order": {
			entries:  []ProfileEntry{job("2022-01", "2022-12"), job("2020-01", "2020-12")},
			expected: 24,
		},
		"unknown dates are ignored": {
			entries:  []ProfileEntry{job("2020-01", "2020-12"), job("", ""), job("2021-01", "")},
			expected: 12,
		},
		"current job": {
			entries:  []ProfileEntry{{Start: "2026-01", Current: true}, job("2025-06", "2026-02")},
			expected: 19, // 2025-06 up to today (2026-12)
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := MergedMonths(test.entries, today); got != test.expected {
				t.Fatalf("expected %d months, got %d", test.expected, got)
			}
		})
	}
}

func TestExperienceMonthsOnlyCountsJobs(t *testing.T) {
	profile := ResumeProfile{Entries: []ProfileEntry{
		job("2020-01", "2020-12"),
		{Kind: EntryEducation, Start: "2016-01", End: "2019-12"},
		{Kind: EntryProject, Start: "2021-01", End: "2021-12"},
		job("2020-06", "2021-05"),
	}}

	if got := profile.ExperienceMonths(today); got != 17 {
		t.Fatalf("expected 17 months of experience, got %d", got)
	}
}

func TestSanitizeDates(t *testing.T) {
	tests := map[string]struct {
		entry    ProfileEntry
		expected ProfileEntry
	}{
		"valid dates are kept": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "2021-09", End: "2024-11"},
			expected: ProfileEntry{Kind: EntryExperience, Start: "2021-09", End: "2024-11"},
		},
		"invalid format is dropped": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "09/2021", End: "2024-11"},
			expected: ProfileEntry{Kind: EntryExperience, End: "2024-11"},
		},
		"current has no end": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "2024-01", End: "2024-06", Current: true},
			expected: ProfileEntry{Kind: EntryExperience, Start: "2024-01", Current: true},
		},
		"starting in the future loses both dates": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "2027-01", Current: true},
			expected: ProfileEntry{Kind: EntryExperience},
		},
		"ending before starting loses both dates": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "2024-11", End: "2024-01"},
			expected: ProfileEntry{Kind: EntryExperience},
		},
		"a job cannot end in the future": {
			entry:    ProfileEntry{Kind: EntryExperience, Start: "2026-01", End: "2027-06"},
			expected: ProfileEntry{Kind: EntryExperience, Start: "2026-01", End: "2026-12"},
		},
		"education may end in the future": {
			entry:    ProfileEntry{Kind: EntryEducation, Start: "2022-01", End: "2027-12"},
			expected: ProfileEntry{Kind: EntryEducation, Start: "2022-01", End: "2027-12"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := test.entry.SanitizeDates(today)
			if got.Start != test.expected.Start || got.End != test.expected.End || got.Current != test.expected.Current {
				t.Fatalf("expected %+v, got %+v", test.expected, got)
			}
		})
	}
}

func TestProfileEntryLookup(t *testing.T) {
	profile := ResumeProfile{Entries: []ProfileEntry{{ID: "E1", Title: "Engineer"}, {ID: "E2"}}}

	entry, found := profile.Entry("E1")
	if !found || entry.Title != "Engineer" {
		t.Fatalf("expected to find E1, got %+v / %v", entry, found)
	}
	if _, found := profile.Entry("E9"); found {
		t.Fatal("expected an unknown ID not to be found")
	}
}

func TestValidMonth(t *testing.T) {
	for _, value := range []string{"2024-01", "1999-12"} {
		if !ValidMonth(value) {
			t.Errorf("%q should be valid", value)
		}
	}

	for _, value := range []string{"", "2024", "01/2024", "2024-13", "2024-1", "present"} {
		if ValidMonth(value) {
			t.Errorf("%q should be invalid", value)
		}
	}
}
