package http

import (
	nethttp "net/http"

	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
)

// Suggest drafts a job and its criteria from a briefing. Nothing is saved: the
// answer uses the field names of the create job and add criterion requests, so
// it can be reviewed and then sent to them.
func (h *Handler) Suggest(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	var req suggestJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Abort(c, validationError())
		return
	}

	suggestion, err := h.suggestJob.Execute(
		c.Request.Context(),
		sessionshttp.UserID(c),
		companyID,
		req.Briefing,
	)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, jobSuggestionResponseFrom(suggestion))
}
