package http

import (
	nethttp "net/http"

	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
)

// EvaluateApplications starts the evaluation of every application that has not
// been evaluated yet. It answers right away; the work continues in background.
func (h *Handler) EvaluateApplications(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	queued, err := h.evaluateApplications.Execute(
		c.Request.Context(),
		sessionshttp.UserID(c),
		companyID,
		jobID,
	)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusAccepted, evaluateResponse{Queued: queued})
}

// EvaluateApplication starts the evaluation of one application, which can be
// used to evaluate it again.
func (h *Handler) EvaluateApplication(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	applicationID, ok := parseUUIDParam(c, "applicationID")
	if !ok {
		return
	}

	err := h.evaluateApplication.Execute(
		c.Request.Context(),
		sessionshttp.UserID(c),
		companyID,
		jobID,
		applicationID,
	)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusAccepted, evaluateResponse{Queued: 1})
}
