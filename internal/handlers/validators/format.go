package validators

import (
	"github.com/go-playground/validator/v10"
)

// FormatValidationError converts validator error into a map[field]message
func FormatValidationError(err error) map[string]string {
	out := map[string]string{}
	if err == nil {
		return out
	}
	if ves, ok := err.(validator.ValidationErrors); ok {
		for _, ve := range ves {
			field := ve.Field()
			tag := ve.Tag()
			var msg string
			switch tag {
			case "required":
				msg = "is required"
			case "min":
				msg = "value is too short"
			case "max":
				msg = "value is too long"
			case "url":
				msg = "must be a valid URL"
			default:
				msg = ve.Error()
			}
			out[field] = msg
		}
	} else {
		out["error"] = err.Error()
	}
	return out
}
