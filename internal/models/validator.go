package models

import (
	"fmt"
	"time"

	"gopkg.in/go-playground/validator.v9"
)

// CustomValidator holds the validator instance
type CustomValidator struct {
	validator *validator.Validate
}

// NewCustomValidator creates a new custom validator with registered rules
func NewCustomValidator() *CustomValidator {
	v := validator.New()

	// Register custom validation for DOB
	v.RegisterValidation("dob", validateDOB)

	return &CustomValidator{validator: v}
}

// Validate validates a struct
func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return err
	}
	return nil
}

// validateDOB validates the date of birth format and logic
func validateDOB(fl validator.FieldLevel) bool {
	dobStr := fl.Field().String()

	// Parse the date
	dob, err := time.Parse("2006-01-02", dobStr)
	if err != nil {
		return false
	}

	// Check if DOB is in the past
	if dob.After(time.Now()) {
		return false
	}

	// Check if DOB is not too far in the past (optional: max 150 years)
	maxAge := time.Now().AddDate(-150, 0, 0)
	if dob.Before(maxAge) {
		return false
	}

	return true
}

// FormatValidationError formats validation errors to human-readable format
func FormatValidationError(err error) map[string]string {
	errors := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldError := range validationErrors {
			field := fieldError.Field()
			tag := fieldError.Tag()

			message := fmt.Sprintf("field %s is invalid (%s)", field, tag)

			switch tag {
			case "required":
				message = fmt.Sprintf("%s is required", field)
			case "min":
				message = fmt.Sprintf("%s is too short", field)
			case "max":
				message = fmt.Sprintf("%s is too long", field)
			case "dob":
				message = fmt.Sprintf("%s must be a valid past date in format YYYY-MM-DD", field)
			}

			errors[field] = message
		}
	}

	return errors
}
