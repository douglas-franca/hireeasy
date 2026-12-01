package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

const (
	DefaultEvaluationConcurrency = 2

	// evaluationTimeout bounds one application, including both AI steps and their retries.
	evaluationTimeout = 5 * time.Minute
	// failureRecordTimeout bounds the write that records a failure.
	failureRecordTimeout = 10 * time.Second
	// invalidResponseAttempts is how many times an invalid AI answer is retried.
	invalidResponseAttempts = 2
)

// EvaluationRunner evaluates claimed applications in the background, in two
// steps: the resume is first split into a profile of entries (once, and stored),
// and then every criterion is rated from that profile.
// It is shared by the use cases that start evaluations.
type EvaluationRunner struct {
	repository  domain.Repository
	extractor   ResumeExtractor
	evaluator   ResumeEvaluator
	concurrency int

	// now gives the date the durations are measured against. Tests replace it.
	now func() time.Time
	// spawn starts the background work. Tests replace it to run synchronously.
	spawn func(func())
}

func NewEvaluationRunner(
	repository domain.Repository,
	extractor ResumeExtractor,
	evaluator ResumeEvaluator,
	concurrency int,
) *EvaluationRunner {
	if concurrency < 1 {
		concurrency = DefaultEvaluationConcurrency
	}

	return &EvaluationRunner{
		repository:  repository,
		extractor:   extractor,
		evaluator:   evaluator,
		concurrency: concurrency,
		now:         time.Now,
		spawn: func(work func()) {
			go work()
		},
	}
}

// Start evaluates the already claimed applications without blocking the caller.
// With reextract, the resume is read again even if a profile is already stored.
func (r *EvaluationRunner) Start(job *domain.Job, applicationIDs []uuid.UUID, reextract bool) {
	r.spawn(func() {
		r.run(job, applicationIDs, reextract)
	})
}

// run blocks until every application has been evaluated or has failed.
func (r *EvaluationRunner) run(job *domain.Job, applicationIDs []uuid.UUID, reextract bool) {
	ctx, cancel := context.WithTimeout(context.Background(), failureRecordTimeout)
	criteria, err := r.repository.ListCriteria(ctx, job.ID)
	cancel()
	if err != nil {
		for _, applicationID := range applicationIDs {
			r.recordFailure(applicationID, err)
		}

		return
	}

	slots := make(chan struct{}, r.concurrency)

	var wg sync.WaitGroup
	for _, applicationID := range applicationIDs {
		slots <- struct{}{}
		wg.Add(1)

		go func() {
			defer wg.Done()
			defer func() { <-slots }()

			r.evaluateOne(job, criteria, applicationID, reextract)
		}()
	}

	wg.Wait()
}

func (r *EvaluationRunner) evaluateOne(
	job *domain.Job,
	criteria []domain.Criterion,
	applicationID uuid.UUID,
	reextract bool,
) {
	defer func() {
		if recovered := recover(); recovered != nil {
			r.recordFailure(applicationID, fmt.Errorf("panic: %v", recovered))
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), evaluationTimeout)
	defer cancel()

	if err := r.evaluate(ctx, job, criteria, applicationID, reextract); err != nil {
		r.recordFailure(applicationID, err)
	}
}

func (r *EvaluationRunner) evaluate(
	ctx context.Context,
	job *domain.Job,
	criteria []domain.Criterion,
	applicationID uuid.UUID,
	reextract bool,
) error {
	today := r.now()

	profile, err := r.profileOf(ctx, job.ID, applicationID, reextract, today)
	if err != nil {
		return err
	}

	request := EvaluationRequest{
		Job:      *job,
		Criteria: criteria,
		Profile:  *profile,
		Today:    today,
	}

	var evaluation *domain.CompletedEvaluation
	for attempt := 1; attempt <= invalidResponseAttempts; attempt++ {
		evaluation, err = r.evaluateOnce(ctx, applicationID, request)
		if !errors.Is(err, ErrAIInvalidResponse) {
			break
		}
	}
	if err != nil {
		return err
	}

	return r.repository.SaveEvaluation(ctx, evaluation)
}

func (r *EvaluationRunner) evaluateOnce(
	ctx context.Context,
	applicationID uuid.UUID,
	request EvaluationRequest,
) (*domain.CompletedEvaluation, error) {
	result, err := r.evaluator.Evaluate(ctx, request)
	if err != nil {
		return nil, err
	}

	return buildEvaluation(applicationID, request.Criteria, request.Profile, request.Today, result)
}

// profileOf returns the profile of the application's resume: the stored one,
// unless reextract is set or none has been stored yet, in which case the resume
// is read again and the new profile is stored.
func (r *EvaluationRunner) profileOf(
	ctx context.Context,
	jobID uuid.UUID,
	applicationID uuid.UUID,
	reextract bool,
	today time.Time,
) (*domain.ResumeProfile, error) {
	if !reextract {
		stored, err := r.repository.FindResumeProfile(ctx, jobID, applicationID)
		if err != nil {
			return nil, err
		}
		if stored != nil && len(stored.Entries) > 0 {
			return stored, nil
		}
	}

	resume, err := r.repository.FindResume(ctx, jobID, applicationID)
	if err != nil {
		return nil, err
	}

	var profile *domain.ResumeProfile
	var model string
	for attempt := 1; attempt <= invalidResponseAttempts; attempt++ {
		profile, model, err = r.extractOnce(ctx, resume.Content, today)
		if !errors.Is(err, ErrAIInvalidResponse) && !errors.Is(err, ErrResumeUnreadable) {
			break
		}
	}
	if err != nil {
		return nil, err
	}

	if err := r.repository.SaveResumeProfile(ctx, applicationID, profile, model); err != nil {
		return nil, err
	}

	return profile, nil
}

func (r *EvaluationRunner) extractOnce(
	ctx context.Context,
	pdf []byte,
	today time.Time,
) (*domain.ResumeProfile, string, error) {
	result, err := r.extractor.Extract(ctx, pdf)
	if err != nil {
		return nil, "", err
	}

	profile, err := normalizeProfile(result.Entries, today)
	if err != nil {
		return nil, "", err
	}

	return profile, result.Model, nil
}

// recordFailure stores a safe failure code. Only the code and the error text are
// logged: never the resume or the evaluator's raw answer.
func (r *EvaluationRunner) recordFailure(applicationID uuid.UUID, cause error) {
	code := evaluationErrorCode(cause)

	log.Printf("evaluation failed: application=%s code=%s cause=%v", applicationID, code, cause)

	ctx, cancel := context.WithTimeout(context.Background(), failureRecordTimeout)
	defer cancel()

	if err := r.repository.FailEvaluation(ctx, applicationID, code); err != nil {
		log.Printf("could not record evaluation failure: application=%s cause=%v", applicationID, err)
	}
}

func evaluationErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrResumeUnreadable):
		return domain.EvaluationErrorResumeUnreadable
	case errors.Is(err, ErrAIInvalidResponse):
		return domain.EvaluationErrorInvalidResponse
	case errors.Is(err, ErrAIRateLimited):
		return domain.EvaluationErrorRateLimited
	case errors.Is(err, ErrAIUnavailable):
		return domain.EvaluationErrorProvider
	default:
		return domain.EvaluationErrorInternal
	}
}
