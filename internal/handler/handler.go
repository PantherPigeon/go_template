package handler

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

func Validate(data interface{}) error {
	if err := validate.Struct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			// Return first validation error
			for _, e := range validationErrors {
				return fmt.Errorf("field '%s' validation failed on '%s' tag", e.Field(), e.Tag())
			}
		}
		return err
	}
	return nil
}
