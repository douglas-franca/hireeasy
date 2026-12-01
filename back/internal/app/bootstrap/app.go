package bootstrap

import (
	"context"
	"os"
	"strconv"
	"time"

	apphttp "github.com/douglas-franca/hireeasy/internal/app/http"
	companiesapp "github.com/douglas-franca/hireeasy/internal/modules/companies/app"
	companiespostgres "github.com/douglas-franca/hireeasy/internal/modules/companies/infra/postgres"
	companieshttp "github.com/douglas-franca/hireeasy/internal/modules/companies/transport/http"
	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	jobspostgres "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/postgres"
	jobshttp "github.com/douglas-franca/hireeasy/internal/modules/jobs/transport/http"
	sessionsapp "github.com/douglas-franca/hireeasy/internal/modules/sessions/app"
	sessionspostgres "github.com/douglas-franca/hireeasy/internal/modules/sessions/infra/postgres"
	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/email"
	"github.com/douglas-franca/hireeasy/internal/platform/postgres"

	usersapp "github.com/douglas-franca/hireeasy/internal/modules/users/app"
	userspostgres "github.com/douglas-franca/hireeasy/internal/modules/users/infra/postgres"
	usershttp "github.com/douglas-franca/hireeasy/internal/modules/users/transport/http"
)

func NewApp(ctx context.Context) (*App, error) {
	db, err := postgres.NewPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}

	router := apphttp.NewRouter()

	api := router.Group("/api/v1")

	userRepo := userspostgres.NewRepository(db)
	verifyURL := os.Getenv("VERIFY_EMAIL_URL")
	mailer := email.NewResend(os.Getenv("RESEND_API_KEY"), os.Getenv("EMAIL_FROM"), verifyURL)
	issuer := usersapp.NewVerificationTokenIssuer(userRepo, mailer, 24*time.Hour)
	userHandler := usershttp.NewHandler(
		usersapp.NewRegisterUser(userRepo, os.Getenv("PASSWORD_PEPPER"), issuer),
		usersapp.NewGetCurrentUser(userRepo),
		usersapp.NewUpdateCurrentUser(userRepo),
		usersapp.NewDeleteCurrentUser(userRepo, userRepo),
		usersapp.NewRequestEmailVerification(userRepo, issuer),
		usersapp.NewConfirmEmailVerification(userRepo),
	)
	duration := 7 * 24 * time.Hour
	if hours, err := strconv.Atoi(os.Getenv("SESSION_DURATION_HOURS")); err == nil && hours > 0 {
		duration = time.Duration(hours) * time.Hour
	}
	secureCookie := os.Getenv("COOKIE_SECURE") == "true"
	sessionRepo := sessionspostgres.NewRepository(db)
	createSession := sessionsapp.NewCreateSession(userRepo, sessionRepo, os.Getenv("PASSWORD_PEPPER"), duration)
	deleteSession := sessionsapp.NewDeleteSession(sessionRepo)
	authenticateSession := sessionsapp.NewAuthenticateSession(sessionRepo)
	sessionHandler := sessionshttp.NewHandler(createSession, deleteSession, secureCookie, duration)
	auth := sessionshttp.Required(authenticateSession)
	companyRepo := companiespostgres.NewRepository(db)
	companyHandler := companieshttp.NewHandler(companiesapp.NewCreateCompany(companyRepo), companiesapp.NewListCompanies(companyRepo), companiesapp.NewGetCompany(companyRepo))

	jobRepo := jobspostgres.NewRepository(db)
	access := companyAccess{getCompany: companiesapp.NewGetCompany(companyRepo)}

	extractor, evaluator, drafter, err := newAIProviders()
	if err != nil {
		db.Close()
		return nil, err
	}
	// Evaluations interrupted by a restart would stay "evaluating" forever.
	if err := jobRepo.ResetStaleEvaluations(ctx); err != nil {
		db.Close()
		return nil, err
	}
	evaluationRunner := jobsapp.NewEvaluationRunner(jobRepo, extractor, evaluator, evaluationConcurrency())

	jobHandler := jobshttp.NewHandler(jobshttp.HandlerDeps{
		Create:               jobsapp.NewCreateJob(access, jobRepo),
		List:                 jobsapp.NewListJobs(access, jobRepo),
		Get:                  jobsapp.NewGetJob(access, jobRepo),
		Publish:              jobsapp.NewPublishJob(access, jobRepo),
		AddCriterion:         jobsapp.NewAddJobCriterion(access, jobRepo),
		GetPublic:            jobsapp.NewGetPublicJob(jobRepo),
		Apply:                jobsapp.NewApplyToJob(jobRepo),
		ListApplications:     jobsapp.NewListApplications(access, jobRepo),
		GetApplication:       jobsapp.NewGetApplication(access, jobRepo),
		GetApplicationFile:   jobsapp.NewGetApplicationResume(access, jobRepo),
		EvaluateApplications: jobsapp.NewEvaluateApplications(access, jobRepo, evaluationRunner),
		EvaluateApplication:  jobsapp.NewEvaluateApplication(access, jobRepo, evaluationRunner),
		SuggestJob:           jobsapp.NewSuggestJob(access, drafter),
	})

	usershttp.RegisterRoutes(api, userHandler, auth)
	api.POST("/sessions", sessionHandler.Create)
	api.DELETE("/sessions/current", sessionHandler.Delete)
	companieshttp.RegisterRoutes(api, companyHandler, auth)
	jobshttp.RegisterRoutes(api, jobHandler, auth)

	return &App{
		Router: router,
		close:  db.Close,
	}, nil
}
