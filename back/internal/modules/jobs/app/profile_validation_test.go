package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

func TestNormalizeProfileAssignsIDsInOrder(t *testing.T) {
	entries := []domain.ProfileEntry{
		{ID: "wrong", Kind: domain.EntryExperience, Title: "Engineer", Start: "2024-01", Current: true},
		{ID: "E1", Kind: domain.EntryEducation, Title: "Computer Science", Start: "2016-01", End: "2019-12"},
		{Kind: domain.EntrySkills, Title: "Skills", Technologies: []string{"Go"}},
	}

	profile, err := normalizeProfile(entries, testToday)
	if err != nil {
		t.Fatal(err)
	}

	for index, entry := range profile.Entries {
		if expected := fmt.Sprintf("E%d", index+1); entry.ID != expected {
			t.Fatalf("expected ID %s, got %s", expected, entry.ID)
		}
	}
	if profile.Entries[0].Title != "Engineer" || profile.Entries[2].Kind != domain.EntrySkills {
		t.Fatal("expected the order of the resume to be kept")
	}
}

func TestNormalizeProfileDropsEmptyEntriesWithoutLeavingGapsInIDs(t *testing.T) {
	entries := []domain.ProfileEntry{
		{Kind: domain.EntryExperience, Title: "Engineer"},
		{Kind: domain.EntryOther},
		{Kind: domain.EntryProject, Title: "   ", Bullets: []string{" ", ""}},
		{Kind: domain.EntrySkills, Technologies: []string{"Go"}},
	}

	profile, err := normalizeProfile(entries, testToday)
	if err != nil {
		t.Fatal(err)
	}

	if len(profile.Entries) != 2 || profile.Entries[0].ID != "E1" || profile.Entries[1].ID != "E2" {
		t.Fatalf("expected 2 entries with consecutive IDs, got %+v", profile.Entries)
	}
}

func TestNormalizeProfileTurnsUnknownKindIntoOther(t *testing.T) {
	profile, err := normalizeProfile([]domain.ProfileEntry{
		{Kind: "hobby", Title: "Chess"},
		{Kind: "", Title: "Something"},
	}, testToday)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range profile.Entries {
		if entry.Kind != domain.EntryOther {
			t.Fatalf("expected other, got %q", entry.Kind)
		}
	}
}

func TestNormalizeProfileChecksDates(t *testing.T) {
	profile, err := normalizeProfile([]domain.ProfileEntry{
		{Kind: domain.EntryExperience, Title: "valid", Start: "2021-09", End: "2024-11"},
		{Kind: domain.EntryExperience, Title: "future start", Start: "2030-01", Current: true},
		{Kind: domain.EntryExperience, Title: "backwards", Start: "2024-11", End: "2024-01"},
		{Kind: domain.EntryExperience, Title: "bad format", Start: "09/2021", End: "11/2024"},
		{Kind: domain.EntryExperience, Title: "current", Start: "2024-01", End: "2024-06", Current: true},
	}, testToday)
	if err != nil {
		t.Fatal(err)
	}

	byTitle := map[string]domain.ProfileEntry{}
	for _, entry := range profile.Entries {
		byTitle[entry.Title] = entry
	}

	if valid := byTitle["valid"]; valid.Start != "2021-09" || valid.End != "2024-11" {
		t.Fatalf("expected valid dates to be kept, got %+v", valid)
	}
	for _, title := range []string{"future start", "backwards", "bad format"} {
		if entry := byTitle[title]; entry.Start != "" || entry.End != "" || entry.Current {
			t.Fatalf("%s: expected dates to be dropped, got %+v", title, entry)
		}
	}
	if current := byTitle["current"]; current.End != "" || !current.Current {
		t.Fatalf("expected a current entry without end, got %+v", current)
	}
}

func TestNormalizeProfileTrimsTextsAndLists(t *testing.T) {
	bullets := make([]string, 0, 20)
	for index := range 20 {
		bullets = append(bullets, fmt.Sprintf("  fato %d  ", index))
	}
	technologies := make([]string, 0, 40)
	for index := range 40 {
		technologies = append(technologies, fmt.Sprintf("tech%d", index))
	}

	profile, err := normalizeProfile([]domain.ProfileEntry{{
		Kind:         domain.EntryExperience,
		Title:        strings.Repeat("é", maxProfileTitleLength+30),
		Organization: "  Empresa  ",
		Bullets:      append(bullets, strings.Repeat("x", maxProfileBulletLength+10)),
		Technologies: technologies,
	}}, testToday)
	if err != nil {
		t.Fatal(err)
	}

	entry := profile.Entries[0]
	if len([]rune(entry.Title)) != maxProfileTitleLength || entry.Organization != "Empresa" {
		t.Fatal("expected titles to be trimmed")
	}
	if len(entry.Bullets) != maxProfileBullets || entry.Bullets[0] != "fato 0" {
		t.Fatalf("expected %d trimmed bullets, got %d", maxProfileBullets, len(entry.Bullets))
	}
	if len(entry.Technologies) != maxProfileTechnologies {
		t.Fatalf("expected %d technologies, got %d", maxProfileTechnologies, len(entry.Technologies))
	}
}

func TestNormalizeProfileLimitsTheNumberOfEntries(t *testing.T) {
	entries := make([]domain.ProfileEntry, 0, maxProfileEntries+10)
	for index := range maxProfileEntries + 10 {
		entries = append(entries, domain.ProfileEntry{Kind: domain.EntryProject, Title: fmt.Sprintf("project %d", index)})
	}

	profile, err := normalizeProfile(entries, testToday)
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.Entries) != maxProfileEntries {
		t.Fatalf("expected %d entries, got %d", maxProfileEntries, len(profile.Entries))
	}
}

func TestNormalizeProfileReportsAnUnreadableResume(t *testing.T) {
	tests := map[string][]domain.ProfileEntry{
		"no entries":      nil,
		"only blank ones": {{Kind: domain.EntryExperience}, {Kind: domain.EntryOther, Bullets: []string{" "}}},
	}

	for name, entries := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := normalizeProfile(entries, testToday)
			if !errors.Is(err, ErrResumeUnreadable) {
				t.Fatalf("expected ErrResumeUnreadable, got %v", err)
			}
		})
	}
}
