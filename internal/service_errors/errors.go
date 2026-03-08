package service_errors

// ServiceError is a domain error with a machine-readable code and an optional cause.
type ServiceError struct {
	Code  string // e.g. "USER_NOT_FOUND"
	Cause error
}

func (e *ServiceError) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Cause.Error()
	}
	return e.Code
}

func (e *ServiceError) Unwrap() error { return e.Cause }
