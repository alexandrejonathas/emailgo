package internalvalidators

import (
	"errors"

	"github.com/go-playground/validator/v10"
)


func ValidateStruct(s interface{}) error {
	// This function can be implemented using a validation library like go-playground/validator
	// For example:
	validate := validator.New()
	err := validate.Struct(s)

	if err == nil {
		return nil
	}

	validationrErrors := err.(validator.ValidationErrors)
	validationError := validationrErrors[0]

	switch validationError.Tag() {
	case "required":
		return errors.New(validationError.StructField() + " is required")
	case "email":
		return errors.New(validationError.StructField() + " must be a valid email")
	case "uuid4":
		return errors.New(validationError.StructField() + " must be a valid UUIDv4")
	case "min":
		return errors.New(validationError.StructField() + " the minimum length is " + validationError.Param())
	case "max":
		return errors.New(validationError.StructField() + " exceeds the maximum length of " + validationError.Param())
	default:
		return errors.New("Invalid field: " + validationError.Field())
	}
}