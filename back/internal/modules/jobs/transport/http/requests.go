package http

type createJobRequest struct {
	Name             string   `json:"name" binding:"required,max=255"`
	Description      string   `json:"description" binding:"required"`
	Responsibilities []string `json:"responsibilities"`
	Seniority        string   `json:"seniority" binding:"omitempty,oneof=intern junior mid senior"`
}

type addCriterionRequest struct {
	Name           string `json:"name" binding:"required,max=255"`
	Description    string `json:"description" binding:"required"`
	Classification string `json:"classification" binding:"required,oneof=mandatory desirable"`
	Importance     int    `json:"importance" binding:"required,min=1,max=5"`
}

type suggestJobRequest struct {
	Briefing string `json:"briefing" binding:"required,min=20,max=4000"`
}

// applyRequest is sent as multipart/form-data together with the "resume" file.
type applyRequest struct {
	Name  string `form:"name" binding:"required,max=255"`
	Email string `form:"email" binding:"required,email,max=255"`
	Phone string `form:"phone" binding:"omitempty,max=30"`
}
