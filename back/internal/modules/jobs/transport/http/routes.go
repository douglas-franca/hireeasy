package http

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	rg *gin.RouterGroup,
	handler *Handler,
	auth gin.HandlerFunc,
) {
	recruiter := rg.Group("/companies/:companyID/jobs", auth)
	recruiter.POST("", handler.Create)
	recruiter.GET("", handler.List)
	recruiter.POST("/suggest", handler.Suggest)
	recruiter.GET("/:jobID", handler.Get)
	recruiter.POST("/:jobID/criteria", handler.AddCriterion)
	recruiter.POST("/:jobID/publish", handler.Publish)
	recruiter.GET("/:jobID/applications", handler.ListApplications)
	recruiter.POST("/:jobID/applications/evaluate", handler.EvaluateApplications)
	recruiter.GET("/:jobID/applications/:applicationID", handler.GetApplication)
	recruiter.POST("/:jobID/applications/:applicationID/evaluate", handler.EvaluateApplication)
	recruiter.GET("/:jobID/applications/:applicationID/resume", handler.DownloadResume)

	public := rg.Group("/jobs")
	public.GET("/:jobID", handler.GetPublic)
	public.POST("/:jobID/applications", handler.Apply)
}
