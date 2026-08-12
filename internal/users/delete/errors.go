package delete

func NewNotFoundError(msg string) NotFoundError {
	return NotFoundError{Error: "Not Found", Message: msg}
}

type notFoundErr struct {
	message string
}

func (e notFoundErr) Error() string { return e.message }
