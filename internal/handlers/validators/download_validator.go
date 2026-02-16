package validators

import (
	"streaming/internal/handlers/dto"

	"github.com/go-playground/validator/v10"
)

var v2 = validator.New()

func ValidateDownloadRequest(req *dto.DownloadRequest) error {
	return v2.Struct(req)
}
