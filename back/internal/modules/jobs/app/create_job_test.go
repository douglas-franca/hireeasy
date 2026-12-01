package app

import (
	"context"
	"errors"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/douglas-franca/hireeasy/internal/platform/apperror"
	"github.com/google/uuid"
)

func TestCreateJobMapsInputToNewJob(t *testing.T) {
	repository := &fakeRepository{}
	companyID := uuid.New()
	input := CreateJobInput{
		UserID:           uuid.New(),
		CompanyID:        companyID,
		Name:             "Backend Developer",
		Description:      "Build APIs.",
		Responsibilities: []string{"Build APIs", "Review code"},
		Seniority:        domain.SeniorityMid,
	}

	job, err := NewCreateJob(fakeAccess{}, repository).Execute(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}

	if repository.createdJob == nil {
		t.Fatal("expected the repository to receive a new job")
	}
	if repository.createdJob.CompanyID != companyID {
		t.Fatal("expected the company ID to be preserved")
	}
	if repository.createdJob.Name != input.Name || repository.createdJob.Description != input.Description {
		t.Fatal("expected the job details to be preserved")
	}
	if repository.createdJob.Seniority != domain.SeniorityMid {
		t.Fatal("expected the seniority to be preserved")
	}
	if len(repository.createdJob.Responsibilities) != 2 || job.Name != input.Name {
		t.Fatal("expected the created job to be returned")
	}
}

func TestCreateJobReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	repository := &fakeRepository{
		err: expectedErr,
	}

	job, err := NewCreateJob(fakeAccess{}, repository).Execute(
		context.Background(),
		CreateJobInput{},
	)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
	if job != nil {
		t.Fatal("expected no job when creation fails")
	}
}

func TestCreateJobRejectsNonMember(t *testing.T) {
	notMember := apperror.New(apperror.CodeCompanyNotFound, apperror.CategoryNotFound, "Company not found.")
	repository := &fakeRepository{}

	_, err := NewCreateJob(fakeAccess{err: notMember}, repository).Execute(
		context.Background(),
		CreateJobInput{},
	)
	if !errors.Is(err, notMember) {
		t.Fatalf("expected the access error, got %v", err)
	}
	if repository.createdJob != nil {
		t.Fatal("expected no job to be created for a non-member")
	}
}
