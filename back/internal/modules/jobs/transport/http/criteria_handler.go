package http

import (
	nethttp "net/http"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
)

func (h *Handler) AddCriterion(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	var req addCriterionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Abort(c, validationError())
		return
	}

	input := jobsapp.AddJobCriterionInput{
		UserID:         sessionshttp.UserID(c),
		CompanyID:      companyID,
		JobID:          jobID,
		Name:           req.Name,
		Description:    req.Description,
		Classification: domain.Classification(req.Classification),
		Importance:     req.Importance,
	}

	criterion, err := h.addCriterion.Execute(c.Request.Context(), input)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusCreated, criterionResponseFrom(*criterion))
}
