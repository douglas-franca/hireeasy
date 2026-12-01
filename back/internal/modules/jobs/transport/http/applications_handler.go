package http

import (
	"fmt"
	"io"
	nethttp "net/http"
	"path/filepath"
	"strings"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	sessionshttp "github.com/douglas-franca/hireeasy/internal/modules/sessions/transport/http"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
)

// maxApplyBodySize leaves room for the form fields beside the resume file.
const maxApplyBodySize = jobsapp.MaxResumeSize + 1<<20

func (h *Handler) GetPublic(c *gin.Context) {
	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	result, err := h.getPublic.Execute(c.Request.Context(), jobID)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, jobDetailResponseFrom(result))
}

func (h *Handler) Apply(c *gin.Context) {
	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	c.Request.Body = nethttp.MaxBytesReader(c.Writer, c.Request.Body, maxApplyBodySize)

	var req applyRequest
	if err := c.ShouldBind(&req); err != nil {
		httperror.Abort(c, validationError())
		return
	}

	resume, err := readResume(c)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	input := jobsapp.ApplyToJobInput{
		JobID:          jobID,
		Name:           req.Name,
		Email:          req.Email,
		Phone:          req.Phone,
		ResumeFilename: resume.filename,
		ResumePDF:      resume.content,
	}

	application, err := h.apply.Execute(c.Request.Context(), input)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusCreated, applicationResponseFrom(*application))
}

func (h *Handler) ListApplications(c *gin.Context) {
	companyID, ok := parseUUIDParam(c, "companyID")
	if !ok {
		return
	}

	jobID, ok := parseUUIDParam(c, "jobID")
	if !ok {
		return
	}

	applications, err := h.listApplications.Execute(
		c.Request.Context(),
		sessionshttp.UserID(c),
		companyID,
		jobID,
	)
	if err != nil {
		httperror.Abort(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, applicationResponsesFrom(applications))
}

func (h *Handler) GetApplication(c *gin.Context) {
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

	detail, err := h.getApplication.Execute(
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

	c.JSON(nethttp.StatusOK, applicationDetailResponseFrom(detail))
}

func (h *Handler) DownloadResume(c *gin.Context) {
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

	resume, err := h.getApplicationFile.Execute(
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

	disposition := fmt.Sprintf("attachment; filename=%q", resume.Filename)
	c.Header("Content-Disposition", disposition)
	c.Data(nethttp.StatusOK, "application/pdf", resume.Content)
}

type uploadedResume struct {
	filename string
	content  []byte
}

// readResume reads the "resume" form file, reading at most one byte beyond
// the limit so oversized files are detected without loading them entirely.
func readResume(c *gin.Context) (*uploadedResume, error) {
	header, err := c.FormFile("resume")
	if err != nil {
		return nil, validationError()
	}

	file, err := header.Open()
	if err != nil {
		return nil, validationError()
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, jobsapp.MaxResumeSize+1))
	if err != nil {
		return nil, validationError()
	}

	return &uploadedResume{
		filename: sanitizeFilename(header.Filename),
		content:  content,
	}, nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' {
			return -1
		}

		return r
	}, name)

	if name == "" || name == "." || name == "/" {
		return "resume.pdf"
	}
	if len(name) > 255 {
		name = name[len(name)-255:]
	}

	return name
}
