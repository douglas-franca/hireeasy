package app

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

func publishedJobRepository() *fakeRepository {
	return &fakeRepository{
		job: &domain.Job{ID: uuid.New(), Status: domain.StatusPublished},
	}
}

func validApplication(jobID uuid.UUID) ApplyToJobInput {
	return ApplyToJobInput{
		JobID:          jobID,
		Name:           "  Ana Silva ",
		Email:          " Ana@Example.COM ",
		ResumeFilename: "cv.pdf",
		ResumePDF:      []byte("%PDF-1.7 content"),
	}
}

func TestApplyToJobNormalizesAndStoresApplication(t *testing.T) {
	repository := publishedJobRepository()

	_, err := NewApplyToJob(repository).Execute(context.Background(), validApplication(repository.job.ID))
	if err != nil {
		t.Fatal(err)
	}

	created := repository.createdApplication
	if created == nil {
		t.Fatal("expected the application to be stored")
	}
	if created.Email != "ana@example.com" || created.Name != "Ana Silva" {
		t.Fatalf("expected normalized fields, got %q / %q", created.Email, created.Name)
	}
}

func TestApplyToJobRejectsUnpublishedJob(t *testing.T) {
	repository := &fakeRepository{
		job: &domain.Job{ID: uuid.New(), Status: domain.StatusDraft},
	}

	_, err := NewApplyToJob(repository).Execute(context.Background(), validApplication(repository.job.ID))
	if !errors.Is(err, domain.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
	if repository.createdApplication != nil {
		t.Fatal("expected no application to be stored")
	}
}

func TestApplyToJobRejectsInvalidResume(t *testing.T) {
	tooLarge := append([]byte("%PDF-"), bytes.Repeat([]byte("a"), MaxResumeSize)...)

	tests := map[string][]byte{
		"not a pdf": []byte("plain text"),
		"empty":     nil,
		"too large": tooLarge,
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			repository := publishedJobRepository()
			input := validApplication(repository.job.ID)
			input.ResumePDF = content

			_, err := NewApplyToJob(repository).Execute(context.Background(), input)
			if !errors.Is(err, domain.ErrInvalidResume) {
				t.Fatalf("expected ErrInvalidResume, got %v", err)
			}
			if repository.createdApplication != nil {
				t.Fatal("expected no application to be stored")
			}
		})
	}
}

func TestApplyToJobReturnsDuplicateError(t *testing.T) {
	repository := publishedJobRepository()
	repository.err = domain.ErrApplicationAlreadyExists

	_, err := NewApplyToJob(repository).Execute(context.Background(), validApplication(repository.job.ID))
	if !errors.Is(err, domain.ErrApplicationAlreadyExists) {
		t.Fatalf("expected ErrApplicationAlreadyExists, got %v", err)
	}
}
