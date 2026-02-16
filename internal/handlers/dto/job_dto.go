package dto

type JobCreateRequest struct {
	Name string `json:"name" validate:"required,min=3,max=100"`
}

type JobResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
