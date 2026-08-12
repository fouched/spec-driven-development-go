package update

import (
	"encoding/json"
	"mime"
	"net/mail"
	"strings"

	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
	"github.com/google/uuid"
)

func ParseAndValidate(routeCtx dispatcher.RouteContext) (string, UpdateUserRequest, *ValidationError) {
	userID := routeCtx.PathParams["userId"]
	req := UpdateUserRequest{}
	validation := &ValidationError{Errors: []ValidationFieldError{}}

	parsed, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil || parsed.Version() != 4 {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "userId",
			Message: "userId must be a valid UUID v4",
		})
	}

	if !isJSONContentType(routeCtx.Header("content-type")) {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "Content-Type",
			Message: "Content-Type must be application/json",
		})
		return userID, req, validation
	}

	dec := json.NewDecoder(strings.NewReader(routeCtx.Body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "body",
			Message: "Malformed JSON request body",
		})
		return userID, req, validation
	}

	if req.FirstName == nil && req.LastName == nil && req.Email == nil {
		validation.Errors = append(validation.Errors, ValidationFieldError{
			Field:   "body",
			Message: "At least one field must be provided for update",
		})
	}

	if req.FirstName != nil {
		v := strings.TrimSpace(*req.FirstName)
		if len(v) < 1 || len(v) > 100 {
			validation.Errors = append(validation.Errors, ValidationFieldError{
				Field:   "firstName",
				Message: "First name must be between 1 and 100 characters",
			})
		}
	}
	if req.LastName != nil {
		v := strings.TrimSpace(*req.LastName)
		if len(v) < 1 || len(v) > 100 {
			validation.Errors = append(validation.Errors, ValidationFieldError{
				Field:   "lastName",
				Message: "Last name must be between 1 and 100 characters",
			})
		}
	}
	if req.Email != nil {
		v := strings.TrimSpace(*req.Email)
		if !isValidEmail(v) {
			validation.Errors = append(validation.Errors, ValidationFieldError{
				Field:   "email",
				Message: "Invalid email format",
			})
		}
	}

	if len(validation.Errors) > 0 {
		return userID, req, validation
	}

	if req.FirstName != nil {
		v := strings.TrimSpace(*req.FirstName)
		req.FirstName = &v
	}
	if req.LastName != nil {
		v := strings.TrimSpace(*req.LastName)
		req.LastName = &v
	}
	if req.Email != nil {
		v := strings.TrimSpace(*req.Email)
		req.Email = &v
	}

	return userID, req, nil
}

func isJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
