package app

import (
	"context"
	"sync"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type fakeAccess struct {
	err error
}

func (a fakeAccess) EnsureMember(context.Context, uuid.UUID, uuid.UUID) error {
	return a.err
}

type fakeRepository struct {
	job          *domain.Job
	criteria     []domain.Criterion
	criteriaSize int64
	application  *domain.Application

	// Applications returned by ClaimPendingApplications.
	claimable []uuid.UUID
	claimErr  error

	createdJob         *domain.NewJob
	createdCriterion   *domain.NewCriterion
	createdApplication *domain.NewApplication
	published          bool

	claimedPending bool
	claimedOne     bool

	mu       sync.Mutex
	saved    []*domain.CompletedEvaluation
	failures map[uuid.UUID]string
	// profiles holds the resume profile stored for each application.
	profiles      map[uuid.UUID]*domain.ResumeProfile
	profileModels map[uuid.UUID]string

	err error
}

func (r *fakeRepository) Create(_ context.Context, job *domain.NewJob) (*domain.Job, error) {
	r.createdJob = job
	if r.err != nil {
		return nil, r.err
	}

	return &domain.Job{
		ID:               uuid.New(),
		CompanyID:        job.CompanyID,
		Name:             job.Name,
		Description:      job.Description,
		Responsibilities: job.Responsibilities,
		Seniority:        job.Seniority,
		Status:           domain.StatusDraft,
	}, nil
}

func (r *fakeRepository) ListByCompany(context.Context, uuid.UUID) ([]domain.Job, error) {
	return nil, r.err
}

func (r *fakeRepository) FindByCompany(context.Context, uuid.UUID, uuid.UUID) (*domain.Job, error) {
	if r.job == nil {
		return nil, domain.ErrJobNotFound
	}

	return r.job, r.err
}

func (r *fakeRepository) FindPublished(context.Context, uuid.UUID) (*domain.Job, error) {
	if r.job == nil || r.job.Status != domain.StatusPublished {
		return nil, domain.ErrJobNotFound
	}

	return r.job, r.err
}

func (r *fakeRepository) Publish(context.Context, uuid.UUID) (*domain.Job, error) {
	r.published = true

	return &domain.Job{
		ID:     r.job.ID,
		Status: domain.StatusPublished,
	}, r.err
}

func (r *fakeRepository) CreateCriterion(
	_ context.Context,
	criterion *domain.NewCriterion,
) (*domain.Criterion, error) {
	r.createdCriterion = criterion

	return &domain.Criterion{
		ID:    uuid.New(),
		JobID: criterion.JobID,
		Name:  criterion.Name,
	}, r.err
}

func (r *fakeRepository) ListCriteria(context.Context, uuid.UUID) ([]domain.Criterion, error) {
	return r.criteria, r.err
}

func (r *fakeRepository) CountCriteria(context.Context, uuid.UUID) (int64, error) {
	return r.criteriaSize, r.err
}

func (r *fakeRepository) CreateApplication(
	_ context.Context,
	application *domain.NewApplication,
) (*domain.Application, error) {
	r.createdApplication = application
	if r.err != nil {
		return nil, r.err
	}

	return &domain.Application{
		ID:    uuid.New(),
		JobID: application.JobID,
		Email: application.Email,
	}, nil
}

func (r *fakeRepository) ListApplications(context.Context, uuid.UUID) ([]domain.Application, error) {
	return nil, r.err
}

func (r *fakeRepository) FindApplication(context.Context, uuid.UUID, uuid.UUID) (*domain.Application, error) {
	if r.application == nil {
		return nil, domain.ErrApplicationNotFound
	}

	return r.application, r.err
}

// FindResume returns a resume whose content is the application ID, so tests can
// tell applications apart inside the evaluator.
func (r *fakeRepository) FindResume(
	_ context.Context,
	_ uuid.UUID,
	applicationID uuid.UUID,
) (*domain.Resume, error) {
	return &domain.Resume{
		Filename: "cv.pdf",
		Content:  []byte(applicationID.String()),
	}, nil
}

func (r *fakeRepository) SaveResumeProfile(
	_ context.Context,
	applicationID uuid.UUID,
	profile *domain.ResumeProfile,
	model string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.profiles == nil {
		r.profiles = map[uuid.UUID]*domain.ResumeProfile{}
	}
	if r.profileModels == nil {
		r.profileModels = map[uuid.UUID]string{}
	}
	r.profiles[applicationID] = profile
	r.profileModels[applicationID] = model

	return nil
}

func (r *fakeRepository) FindResumeProfile(
	_ context.Context,
	_ uuid.UUID,
	applicationID uuid.UUID,
) (*domain.ResumeProfile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.profiles[applicationID], nil
}

func (r *fakeRepository) ClaimPendingApplications(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	r.claimedPending = true

	return r.claimable, r.claimErr
}

func (r *fakeRepository) ClaimApplication(context.Context, uuid.UUID, uuid.UUID) error {
	r.claimedOne = true

	return r.claimErr
}

func (r *fakeRepository) SaveEvaluation(_ context.Context, evaluation *domain.CompletedEvaluation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.saved = append(r.saved, evaluation)

	return nil
}

func (r *fakeRepository) FailEvaluation(_ context.Context, applicationID uuid.UUID, errorCode string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failures == nil {
		r.failures = map[uuid.UUID]string{}
	}
	r.failures[applicationID] = errorCode

	return nil
}

func (r *fakeRepository) ListCriterionScores(context.Context, uuid.UUID) ([]domain.CriterionScore, error) {
	return nil, r.err
}

func (r *fakeRepository) ResetStaleEvaluations(context.Context) error {
	return r.err
}
