package handlers

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

func validationMessage(err error) string {
	var verr validator.ValidationErrors
	if errors.As(err, &verr) && len(verr) > 0 {
		fe := verr[0]
		switch fe.Tag() {
		case "required":
			return fe.Field() + " is required"
		case "email":
			return "invalid email"
		case "min":
			return fe.Field() + " is too short"
		case "numeric":
			return fe.Field() + " must be numeric"
		case "datetime":
			return fe.Field() + " has invalid date format"
		}
	}
	return "validation failed"
}
