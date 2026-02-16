package dto

type DownloadRequest struct {
	URL string `json:"url" validate:"required,url"`
}
