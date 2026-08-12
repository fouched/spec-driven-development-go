package delete

type ValidationFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Errors []ValidationFieldError `json:"errors"`
}

type NotFoundError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
