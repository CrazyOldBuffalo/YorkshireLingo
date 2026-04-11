package validation

import "github.com/go-playground/validator/v10"

func New() (*validator.Validate, error) {
	validate := validator.New()
	return validate, nil
}
