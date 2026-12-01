package domain

import "github.com/douglas-franca/hireeasy/internal/platform/apperror"

var ErrJobNotFound = apperror.New(apperror.CodeJobNotFound, apperror.CategoryNotFound, "Job not found.")
var ErrJobNotDraft = apperror.New(apperror.CodeJobNotDraft, apperror.CategoryConflict, "The job has already been published.")
var ErrJobCriteriaRequired = apperror.New(apperror.CodeJobCriteriaRequired, apperror.CategoryValidation, "Add at least one criterion before publishing.")
var ErrApplicationAlreadyExists = apperror.New(apperror.CodeApplicationAlreadyExists, apperror.CategoryConflict, "You have already applied to this job.")
var ErrApplicationNotFound = apperror.New(apperror.CodeApplicationNotFound, apperror.CategoryNotFound, "Application not found.")
var ErrJobNotPublished = apperror.New(apperror.CodeJobNotPublished, apperror.CategoryConflict, "Publish the job before evaluating applications.")
var ErrEvaluationInProgress = apperror.New(apperror.CodeEvaluationInProgress, apperror.CategoryConflict, "This application is already being evaluated.")
var ErrInvalidBriefing = apperror.New(apperror.CodeValidationError, apperror.CategoryValidation, "Describe the job in at least 20 characters.")
var ErrAIRateLimited = apperror.New(apperror.CodeAIRateLimited, apperror.CategoryRateLimited, "The AI assistant is busy. Try again in a moment.")
var ErrAIUnavailable = apperror.New(apperror.CodeAIUnavailable, apperror.CategoryUnavailable, "The AI assistant is unavailable. Try again in a moment.")
var ErrInvalidResume = apperror.New(apperror.CodeInvalidResume, apperror.CategoryValidation, "Send the resume as a PDF of up to 5 MB.")
