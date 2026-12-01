package app

import (
	"context"
	"errors"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

func TestPublishJobRequiresCriteria(t *testing.T) {
	repository := &fakeRepository{
		job: &domain.Job{ID: uuid.New(), Status: domain.StatusDraft},
	}

	_, err := NewPublishJob(fakeAccess{}, repository).Execute(
		context.Background(),
		uuid.New(),
		uuid.New(),
		repository.job.ID,
	)
	if !errors.Is(err, domain.ErrJobCriteriaRequired) {
		t.Fatalf("expected ErrJobCriteriaRequired, got %v", err)
	}
	if repository.published {
		t.Fatal("expected the job not to be published")
	}
}

func TestPublishJobPublishesDraftWithCriteria(t *testing.T) {
	repository := &fakeRepository{
		job:          &domain.Job{ID: uuid.New(), Status: domain.StatusDraft},
		criteriaSize: 1,
	}

	job, err := NewPublishJob(fakeAccess{}, repository).Execute(
		context.Background(),
		uuid.New(),
		uuid.New(),
		repository.job.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !repository.published || job.Status != domain.StatusPublished {
		t.Fatal("expected the job to be published")
	}
}

func TestPublishJobRejectsAlreadyPublished(t *testing.T) {
	repository := &fakeRepository{
		job:          &domain.Job{ID: uuid.New(), Status: domain.StatusPublished},
		criteriaSize: 1,
	}

	_, err := NewPublishJob(fakeAccess{}, repository).Execute(
		context.Background(),
		uuid.New(),
		uuid.New(),
		repository.job.ID,
	)
	if !errors.Is(err, domain.ErrJobNotDraft) {
		t.Fatalf("expected ErrJobNotDraft, got %v", err)
	}
}
