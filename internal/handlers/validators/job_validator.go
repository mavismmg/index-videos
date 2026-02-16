package validators

import (
	"streaming/internal/handlers/dto"

	"github.com/go-playground/validator/v10"
)

var v = validator.New()

func ValidateJobCreate(req *dto.JobCreateRequest) error {
	return v.Struct(req)
}
