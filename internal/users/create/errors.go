package create

type ValidationFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Errors []ValidationFieldError `json:"errors"`
}

type ConflictError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type conflictErr struct {
	message string
}

func (e conflictErr) Error() string {
	return e.message
}

func NewConflictError(message string) ConflictError {
	return ConflictError{
		Error:   "Conflict",
		Message: message,
	}
}
