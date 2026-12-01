package http

import (
	nethttp "net/http"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
)

func (h *Handler) Create(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	var req createJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Abort(c, validationError())
		return
	}

	input := jobsapp.CreateJobInput{
		UserID:           sessionshttp.UserID(c),
		CompanyID:        companyID,
		Name:             req.Name,
		Description:      req.Description,
		Responsibilities: req.Responsibilities,
		Seniority:        domain.Seniority(req.Seniority),
	}

	job, err := h.create.Execute(c.Request.Context(), input)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusCreated, jobResponseFrom(job))
}

func (h *Handler) List(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobs, err := h.list.Execute(c.Request.Context(), sessionshttp.UserID(c), companyID)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, jobResponsesFrom(jobs))
}

func (h *Handler) Get(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	result, err := h.get.Execute(c.Request.Context(), sessionshttp.UserID(c), companyID, jobID)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, jobDetailResponseFrom(result))
}

func (h *Handler) Publish(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	job, err := h.publish.Execute(c.Request.Context(), sessionshttp.UserID(c), companyID, jobID)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, jobResponseFrom(job))
}
