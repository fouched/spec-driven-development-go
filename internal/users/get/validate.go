package get

import (
	"strings"

	"github.com/google/uuid"
)

func ValidateUserID(userID string) *ValidationError {
	parsed, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil || parsed.Version() != 4 {
		return &ValidationError{
			Errors: []ValidationFieldError{{
				Field:   "userId",
				Message: "userId must be a valid UUID v4",
			}},
		}
	}
	return nil
}
