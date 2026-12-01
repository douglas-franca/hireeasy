package app

import (
	"bytes"
	"context"
	"strings"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

const MaxResumeSize = 5 << 20

var pdfSignature = []byte("%PDF-")

type ApplyToJobInput struct {
	JobID          uuid.UUID
	Name           string
	Email          string
	Phone          string
	ResumeFilename string
	ResumePDF      []byte
}

type ApplyToJob struct {
	repository domain.Repository
}

func NewApplyToJob(repository domain.Repository) *ApplyToJob {
	return &ApplyToJob{
		repository: repository,
	}
}

func (u *ApplyToJob) Execute(
	ctx context.Context,
	input ApplyToJobInput,
) (*domain.Application, error) {
	job, err := u.repository.FindPublished(ctx, input.JobID)
	if err != nil {
		return nil, err
	}

	if !isValidResume(input.ResumePDF) {
		return nil, domain.ErrInvalidResume
	}

	application := &domain.NewApplication{
		JobID:          job.ID,
		Name:           strings.TrimSpace(input.Name),
		Email:          strings.ToLower(strings.TrimSpace(input.Email)),
		Phone:          strings.TrimSpace(input.Phone),
		ResumeFilename: input.ResumeFilename,
		ResumePDF:      input.ResumePDF,
	}

	return u.repository.CreateApplication(ctx, application)
}

func isValidResume(content []byte) bool {
	return len(content) <= MaxResumeSize && bytes.HasPrefix(content, pdfSignature)
}
