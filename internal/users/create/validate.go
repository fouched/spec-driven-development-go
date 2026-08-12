package create

import (
	"encoding/json"
	"mime"
	"net/mail"
	"strings"

	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
)

func ParseAndValidate(ctx dispatcher.RouteContext) (CreateUserRequest, *ValidationError) {
	req := CreateUserRequest{}
	validation := &ValidationError{Errors: []ValidationFieldError{}}

	if !isJSONContentType(ctx.Header("content-type")) {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "Content-Type",
			Message: "Content-Type must be application/json",
		})
		return req, validation
	}

	dec := json.NewDecoder(strings.NewReader(ctx.Body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "body",
			Message: "Malformed JSON request body",
		})
		return req, validation
	}

	if strings.TrimSpace(req.FirstName) == "" || len(req.FirstName) < 1 || len(req.FirstName) > 100 {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "firstName",
			Message: "First name must be between 1 and 100 characters",
		})
	}
	if strings.TrimSpace(req.LastName) == "" || len(req.LastName) < 1 || len(req.LastName) > 100 {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "lastName",
			Message: "Last name must be between 1 and 100 characters",
		})
	}
	if strings.TrimSpace(req.Email) == "" || !isValidEmail(req.Email) {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "email",
			Message: "Invalid email format",
		})
	}
	if len(req.Password) < 8 || len(req.Password) > 16 {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "password",
			Message: "Password must be between 8 and 16 characters",
		})
	}

	if len(validation.Errors) > 0 {
		return req, validation
	}

	return req, nil
}

func isJSONContentType(contentType string) bool {
	if contentType == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json"
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email
}
