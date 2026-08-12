package get

type UnauthorizedError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type notFoundErr struct {
	message string
}

func (e notFoundErr) Error() string { return e.message }

func NewNotFoundError(msg string) NotFoundError {
	return NotFoundError{Error: "Not Found", Message: msg}
}
