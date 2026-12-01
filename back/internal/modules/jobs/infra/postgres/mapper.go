package postgres

import (
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	jobssqlc "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/postgres/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

func toDomainJob(job jobssqlc.Job) *domain.Job {
	return &domain.Job{
		ID:               job.ID,
		CompanyID:        job.CompanyID,
		Name:             job.Name,
		Description:      job.Description,
		Responsibilities: job.Responsibilities,
		Seniority:        domain.Seniority(job.Seniority.JobSeniority),
		Status:           domain.Status(job.Status),
		PublishedAt:      formatTime(job.PublishedAt),
		CreatedAt:        formatTime(job.CreatedAt),
		UpdatedAt:        formatTime(job.UpdatedAt),
	}
}

func toDomainCriterion(criterion jobssqlc.JobCriterium) *domain.Criterion {
	return &domain.Criterion{
		ID:             criterion.ID,
		JobID:          criterion.JobID,
		Name:           criterion.Name,
		Description:    criterion.Description,
		Classification: domain.Classification(criterion.Classification),
		Importance:     int(criterion.Importance),
		Position:       int(criterion.Position),
		CreatedAt:      formatTime(criterion.CreatedAt),
	}
}

func toDomainApplication(row jobssqlc.JobApplicationOverview) domain.Application {
	return domain.Application{
		ID:             row.ID,
		JobID:          row.JobID,
		Name:           row.Name,
		Email:          row.Email,
		Phone:          row.Phone.String,
		ResumeFilename: row.ResumeFilename,
		CreatedAt:      formatTime(row.CreatedAt),
		Evaluation: domain.Evaluation{
			Status:         domain.EvaluationStatus(row.EvaluationStatus),
			ErrorCode:      row.EvaluationError.String,
			OverallScore:   float64Pointer(row.OverallScore),
			MeetsMandatory: boolPointer(row.MeetsMandatory),
			Summary:        row.EvaluationSummary.String,
			Strengths:      row.EvaluationStrengths,
			Gaps:           row.EvaluationGaps,
			Model:          row.EvaluationModel.String,
			EvaluatedAt:    formatTime(row.EvaluatedAt),
		},
	}
}

func toDomainCriterionScore(row jobssqlc.ListCriterionScoresRow) domain.CriterionScore {
	return domain.CriterionScore{
		CriterionID:    row.CriterionID,
		Name:           row.Name,
		Classification: domain.Classification(row.Classification),
		Importance:     int(row.Importance),
		Rating:         domain.Rating(row.Rating),
		Evidence:       row.Evidence,
		EntryIDs:       row.EntryIds,
		Inferred:       row.Inferred,
		EvidenceMonths: intPointer(row.EvidenceMonths),
		Reasoning:      row.Reasoning,
	}
}

func intPointer(value pgtype.Int4) *int {
	if !value.Valid {
		return nil
	}

	number := int(value.Int32)

	return &number
}

func int4FromPointer(value *int) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}

	return pgtype.Int4{
		Int32: int32(*value),
		Valid: true,
	}
}

func float64Pointer(value pgtype.Float8) *float64 {
	if !value.Valid {
		return nil
	}

	return &value.Float64
}

func boolPointer(value pgtype.Bool) *bool {
	if !value.Valid {
		return nil
	}

	return &value.Bool
}

func nullableText(value string) pgtype.Text {
	return pgtype.Text{
		String: value,
		Valid:  value != "",
	}
}

func formatTime(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}

	return value.Time.Format(time.RFC3339)
}
