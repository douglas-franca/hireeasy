package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	jobssqlc "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/postgres/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// DB is a connection pool: it runs queries and can start transactions.
type DB interface {
	jobssqlc.DBTX
	Begin(context.Context) (pgx.Tx, error)
}

type Repository struct {
	db      DB
	queries *jobssqlc.Queries
}

func NewRepository(db DB) *Repository {
	return &Repository{
		db:      db,
		queries: jobssqlc.New(db),
	}
}

func (r *Repository) Create(ctx context.Context, job *domain.NewJob) (*domain.Job, error) {
	seniority := jobssqlc.NullJobSeniority{
		Valid: job.Seniority != "",
	}

	if seniority.Valid {
		seniority.JobSeniority = jobssqlc.JobSeniority(job.Seniority)
	}

	params := jobssqlc.CreateJobParams{
		CompanyID:        job.CompanyID,
		Name:             job.Name,
		Description:      job.Description,
		Responsibilities: nonNilStrings(job.Responsibilities),
		Seniority:        seniority,
	}

	row, err := r.queries.CreateJob(ctx, params)
	if err != nil {
		return nil, err
	}

	return toDomainJob(row), nil
}

func (r *Repository) ListByCompany(ctx context.Context, companyID uuid.UUID) ([]domain.Job, error) {
	rows, err := r.queries.ListJobsByCompany(ctx, companyID)
	if err != nil {
		return nil, err
	}

	jobs := make([]domain.Job, 0, len(rows))
	for _, row := range rows {
		jobs = append(jobs, *toDomainJob(row))
	}

	return jobs, nil
}

func (r *Repository) FindByCompany(
	ctx context.Context,
	companyID uuid.UUID,
	jobID uuid.UUID,
) (*domain.Job, error) {
	params := jobssqlc.FindJobByCompanyParams{
		ID:        jobID,
		CompanyID: companyID,
	}

	row, err := r.queries.FindJobByCompany(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrJobNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainJob(row), nil
}

func (r *Repository) FindPublished(ctx context.Context, jobID uuid.UUID) (*domain.Job, error) {
	row, err := r.queries.FindPublishedJob(ctx, jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrJobNotFound
	}
	if err != nil {
		return nil, err
	}

	return toDomainJob(row), nil
}

func (r *Repository) Publish(ctx context.Context, jobID uuid.UUID) (*domain.Job, error) {
	row, err := r.queries.PublishJob(ctx, jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrJobNotDraft
	}
	if err != nil {
		return nil, err
	}

	return toDomainJob(row), nil
}

func (r *Repository) CreateCriterion(
	ctx context.Context,
	criterion *domain.NewCriterion,
) (*domain.Criterion, error) {
	params := jobssqlc.CreateCriterionParams{
		JobID:          criterion.JobID,
		Name:           criterion.Name,
		Description:    criterion.Description,
		Classification: jobssqlc.JobCriterionClassification(criterion.Classification),
		Importance:     int16(criterion.Importance),
	}

	row, err := r.queries.CreateCriterion(ctx, params)
	if err != nil {
		return nil, err
	}

	return toDomainCriterion(row), nil
}

func (r *Repository) ListCriteria(ctx context.Context, jobID uuid.UUID) ([]domain.Criterion, error) {
	rows, err := r.queries.ListCriteriaByJob(ctx, jobID)
	if err != nil {
		return nil, err
	}

	criteria := make([]domain.Criterion, 0, len(rows))
	for _, row := range rows {
		criteria = append(criteria, *toDomainCriterion(row))
	}

	return criteria, nil
}

func (r *Repository) CountCriteria(ctx context.Context, jobID uuid.UUID) (int64, error) {
	return r.queries.CountCriteriaByJob(ctx, jobID)
}

func (r *Repository) CreateApplication(
	ctx context.Context,
	application *domain.NewApplication,
) (*domain.Application, error) {
	params := jobssqlc.CreateApplicationParams{
		JobID:          application.JobID,
		Name:           application.Name,
		Email:          application.Email,
		Phone:          nullableText(application.Phone),
		ResumeFilename: application.ResumeFilename,
		ResumePdf:      application.ResumePDF,
	}

	row, err := r.queries.CreateApplication(ctx, params)
	if isApplicationAlreadyExists(err) {
		return nil, domain.ErrApplicationAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	return &domain.Application{
		ID:             row.ID,
		JobID:          application.JobID,
		Name:           application.Name,
		Email:          application.Email,
		Phone:          application.Phone,
		ResumeFilename: application.ResumeFilename,
		CreatedAt:      formatTime(row.CreatedAt),
		Evaluation: domain.Evaluation{
			Status: domain.EvaluationPending,
		},
	}, nil
}

func (r *Repository) ListApplications(
	ctx context.Context,
	jobID uuid.UUID,
) ([]domain.Application, error) {
	rows, err := r.queries.ListApplicationsByJob(ctx, jobID)
	if err != nil {
		return nil, err
	}

	applications := make([]domain.Application, 0, len(rows))
	for _, row := range rows {
		applications = append(applications, toDomainApplication(row))
	}

	return applications, nil
}

func (r *Repository) FindApplication(
	ctx context.Context,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) (*domain.Application, error) {
	params := jobssqlc.FindApplicationByJobParams{
		ID:    applicationID,
		JobID: jobID,
	}

	row, err := r.queries.FindApplicationByJob(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrApplicationNotFound
	}
	if err != nil {
		return nil, err
	}

	application := toDomainApplication(row)

	return &application, nil
}

func (r *Repository) FindResume(
	ctx context.Context,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) (*domain.Resume, error) {
	params := jobssqlc.FindApplicationResumeParams{
		ID:    applicationID,
		JobID: jobID,
	}

	row, err := r.queries.FindApplicationResume(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrApplicationNotFound
	}
	if err != nil {
		return nil, err
	}

	return &domain.Resume{
		Filename: row.ResumeFilename,
		Content:  row.ResumePdf,
	}, nil
}

func (r *Repository) ClaimPendingApplications(
	ctx context.Context,
	jobID uuid.UUID,
) ([]uuid.UUID, error) {
	return r.queries.ClaimPendingApplications(ctx, jobID)
}

func (r *Repository) ClaimApplication(
	ctx context.Context,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) error {
	params := jobssqlc.ClaimApplicationParams{
		ID:    applicationID,
		JobID: jobID,
	}

	_, err := r.queries.ClaimApplication(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrEvaluationInProgress
	}

	return err
}

func (r *Repository) SaveEvaluation(ctx context.Context, evaluation *domain.CompletedEvaluation) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)

	evaluationParams := jobssqlc.SaveEvaluationParams{
		ApplicationID:  evaluation.ApplicationID,
		OverallScore:   pgtype.Float8{Float64: evaluation.OverallScore, Valid: true},
		MeetsMandatory: pgtype.Bool{Bool: evaluation.MeetsMandatory, Valid: true},
		Summary:        nullableText(evaluation.Summary),
		Strengths:      nonNilStrings(evaluation.Strengths),
		Gaps:           nonNilStrings(evaluation.Gaps),
		Model:          nullableText(evaluation.Model),
	}
	if err := queries.SaveEvaluation(ctx, evaluationParams); err != nil {
		return err
	}

	for _, score := range evaluation.Scores {
		scoreParams := jobssqlc.UpsertCriterionScoreParams{
			ApplicationID:  evaluation.ApplicationID,
			CriterionID:    score.CriterionID,
			Rating:         jobssqlc.CriterionRating(score.Rating),
			Evidence:       score.Evidence,
			EntryIds:       nonNilStrings(score.EntryIDs),
			Inferred:       score.Inferred,
			EvidenceMonths: int4FromPointer(score.EvidenceMonths),
			Reasoning:      score.Reasoning,
		}
		if err := queries.UpsertCriterionScore(ctx, scoreParams); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repository) SaveResumeProfile(
	ctx context.Context,
	applicationID uuid.UUID,
	profile *domain.ResumeProfile,
	model string,
) error {
	encoded, err := json.Marshal(profile)
	if err != nil {
		return err
	}

	params := jobssqlc.SaveResumeProfileParams{
		ApplicationID: applicationID,
		Profile:       encoded,
		Model:         nullableText(model),
	}

	return r.queries.SaveResumeProfile(ctx, params)
}

func (r *Repository) FindResumeProfile(
	ctx context.Context,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) (*domain.ResumeProfile, error) {
	params := jobssqlc.FindResumeProfileParams{
		ID:    applicationID,
		JobID: jobID,
	}

	encoded, err := r.queries.FindResumeProfile(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrApplicationNotFound
	}
	if err != nil {
		return nil, err
	}
	if len(encoded) == 0 {
		return nil, nil
	}

	var profile domain.ResumeProfile
	if err := json.Unmarshal(encoded, &profile); err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *Repository) FailEvaluation(
	ctx context.Context,
	applicationID uuid.UUID,
	errorCode string,
) error {
	params := jobssqlc.FailEvaluationParams{
		ApplicationID: applicationID,
		ErrorCode:     nullableText(errorCode),
	}

	return r.queries.FailEvaluation(ctx, params)
}

func (r *Repository) ListCriterionScores(
	ctx context.Context,
	applicationID uuid.UUID,
) ([]domain.CriterionScore, error) {
	rows, err := r.queries.ListCriterionScores(ctx, applicationID)
	if err != nil {
		return nil, err
	}

	scores := make([]domain.CriterionScore, 0, len(rows))
	for _, row := range rows {
		scores = append(scores, toDomainCriterionScore(row))
	}

	return scores, nil
}

func (r *Repository) ResetStaleEvaluations(ctx context.Context) error {
	return r.queries.ResetStaleEvaluations(ctx)
}

// nonNilStrings keeps NOT NULL array columns from receiving a nil slice.
func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
