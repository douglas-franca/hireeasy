package http

import (
	"context"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/douglas-franca/hireeasy/internal/platform/apperror"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type createJobUseCase interface {
	Execute(context.Context, jobsapp.CreateJobInput) (*domain.Job, error)
}

type listJobsUseCase interface {
	Execute(ctx context.Context, userID, companyID uuid.UUID) ([]domain.Job, error)
}

type getJobUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID uuid.UUID) (*jobsapp.JobWithCriteria, error)
}

type publishJobUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID uuid.UUID) (*domain.Job, error)
}

type addJobCriterionUseCase interface {
	Execute(context.Context, jobsapp.AddJobCriterionInput) (*domain.Criterion, error)
}

type getPublicJobUseCase interface {
	Execute(context.Context, uuid.UUID) (*jobsapp.JobWithCriteria, error)
}

type applyToJobUseCase interface {
	Execute(context.Context, jobsapp.ApplyToJobInput) (*domain.Application, error)
}

type listApplicationsUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID uuid.UUID) ([]domain.Application, error)
}

type getApplicationResumeUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID, applicationID uuid.UUID) (*domain.Resume, error)
}

type getApplicationUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID, applicationID uuid.UUID) (*jobsapp.ApplicationDetail, error)
}

type evaluateApplicationsUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID uuid.UUID) (int, error)
}

type evaluateApplicationUseCase interface {
	Execute(ctx context.Context, userID, companyID, jobID, applicationID uuid.UUID) error
}

type suggestJobUseCase interface {
	Execute(ctx context.Context, userID, companyID uuid.UUID, briefing string) (*jobsapp.JobSuggestion, error)
}

type Handler struct {
	create               createJobUseCase
	list                 listJobsUseCase
	get                  getJobUseCase
	publish              publishJobUseCase
	addCriterion         addJobCriterionUseCase
	getPublic            getPublicJobUseCase
	apply                applyToJobUseCase
	listApplications     listApplicationsUseCase
	getApplication       getApplicationUseCase
	getApplicationFile   getApplicationResumeUseCase
	evaluateApplications evaluateApplicationsUseCase
	evaluateApplication  evaluateApplicationUseCase
	suggestJob           suggestJobUseCase
}

type HandlerDeps struct {
	Create               createJobUseCase
	List                 listJobsUseCase
	Get                  getJobUseCase
	Publish              publishJobUseCase
	AddCriterion         addJobCriterionUseCase
	GetPublic            getPublicJobUseCase
	Apply                applyToJobUseCase
	ListApplications     listApplicationsUseCase
	GetApplication       getApplicationUseCase
	GetApplicationFile   getApplicationResumeUseCase
	EvaluateApplications evaluateApplicationsUseCase
	EvaluateApplication  evaluateApplicationUseCase
	SuggestJob           suggestJobUseCase
}

func NewHandler(deps HandlerDeps) *Handler {
	return &Handler{
		create:               deps.Create,
		list:                 deps.List,
		get:                  deps.Get,
		publish:              deps.Publish,
		addCriterion:         deps.AddCriterion,
		getPublic:            deps.GetPublic,
		apply:                deps.Apply,
		listApplications:     deps.ListApplications,
		getApplication:       deps.GetApplication,
		getApplicationFile:   deps.GetApplicationFile,
		evaluateApplications: deps.EvaluateApplications,
		evaluateApplication:  deps.EvaluateApplication,
		suggestJob:           deps.SuggestJob,
	}
}

func validationError() *apperror.Error {
	return apperror.New(
		apperror.CodeValidationError,
		apperror.CategoryValidation,
		"The request is invalid.",
	)
}

// parseUUIDParam reads a UUID path parameter. On failure it aborts the request
// with a validation error and returns false.
func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httperror.Abort(c, validationError())
		return uuid.Nil, false
	}

	return id, true
}
