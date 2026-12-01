package app

import (
	"context"
	"errors"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

func TestAddJobCriterionToDraftJob(t *testing.T) {
	job := &domain.Job{ID: uuid.New(), Status: domain.StatusDraft}
	repository := &fakeRepository{job: job}

	input := AddJobCriterionInput{
		JobID:          job.ID,
		Name:           "Go experience",
		Description:    "2+ years with Go.",
		Classification: domain.ClassificationMandatory,
		Importance:     5,
	}

	criterion, err := NewAddJobCriterion(fakeAccess{}, repository).Execute(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}

	if repository.createdCriterion == nil || repository.createdCriterion.JobID != job.ID {
		t.Fatal("expected the criterion to be created for the job")
	}
	if criterion.Name != input.Name {
		t.Fatal("expected the created criterion to be returned")
	}
}

func TestAddJobCriterionRejectsPublishedJob(t *testing.T) {
	job := &domain.Job{ID: uuid.New(), Status: domain.StatusPublished}
	repository := &fakeRepository{job: job}

	_, err := NewAddJobCriterion(fakeAccess{}, repository).Execute(
		context.Background(),
		AddJobCriterionInput{JobID: job.ID},
	)
	if !errors.Is(err, domain.ErrJobNotDraft) {
		t.Fatalf("expected ErrJobNotDraft, got %v", err)
	}
	if repository.createdCriterion != nil {
		t.Fatal("expected no criterion to be created")
	}
}

func TestAddJobCriterionRejectsNonMember(t *testing.T) {
	denied := errors.New("not a member")
	repository := &fakeRepository{job: &domain.Job{Status: domain.StatusDraft}}

	_, err := NewAddJobCriterion(fakeAccess{err: denied}, repository).Execute(
		context.Background(),
		AddJobCriterionInput{},
	)
	if !errors.Is(err, denied) {
		t.Fatalf("expected the access error, got %v", err)
	}
	if repository.createdCriterion != nil {
		t.Fatal("expected no criterion to be created")
	}
}
