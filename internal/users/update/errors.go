package update

func NewNotFoundError(msg string) NotFoundError {
	return NotFoundError{Error: "Not Found", Message: msg}
}

func NewConflictError(msg string) ConflictError {
	return ConflictError{Error: "Conflict", Message: msg}
}

type notFoundErr struct {
	message string
}

func (e notFoundErr) Error() string { return e.message }

type conflictErr struct {
	message string
}

func (e conflictErr) Error() string { return e.message }
