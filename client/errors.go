package client

import "fmt"

// APIError represents a normalized error returned by the Robot API.
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("robot api error: status=%d message=%s body=%s", e.StatusCode, e.Message, e.Body)
}
