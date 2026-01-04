package groq

import "fmt"

// ErrorResponse represents an error returned by the Groq API.
type ErrorResponse struct {
	// We rename the field to 'GroqError' to avoid conflict with the Error() method.
	// The json tag remains "error" to match the API response.
	GroqError APIError `json:"error"`
}

type APIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
	Param   string `json:"param,omitempty"`
}

// Error satisfies the Go error interface.
func (e *ErrorResponse) Error() string {
	if e.GroqError.Code != "" {
		return fmt.Errorf("groq api error: %s (code: %s) - %s", e.GroqError.Type, e.GroqError.Code, e.GroqError.Message).Error()
	}
	return fmt.Errorf("groq api error: %s - %s", e.GroqError.Type, e.GroqError.Message).Error()
}
