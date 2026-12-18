package laberr

import "fmt"

// Error is a structured, client-safe error returned by lab endpoints and tools.
type Error struct {
	Status  int            `json:"-"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Extra   map[string]any `json:"-"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *Error {
	return New(400, code, message)
}

func WithExtra(err *Error, key string, val any) *Error {
	if err.Extra == nil {
		err.Extra = map[string]any{}
	}
	err.Extra[key] = val
	return err
}

func Wrap(status int, code, message string, cause error) *Error {
	if cause == nil {
		return New(status, code, message)
	}
	return New(status, code, fmt.Sprintf("%s: %v", message, cause))
}

// Body is the wire JSON shape for error responses.
type Body struct {
	OK    bool   `json:"ok"`
	Error *Error `json:"error"`
}
