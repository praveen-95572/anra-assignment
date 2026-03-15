package errpkg

import "fmt"

type Error struct {
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Err)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}

	return &Error{
		Message: msg,
		Err:     err,
	}
}

func New(msg string) error {
	return &Error{
		Message: msg,
	}
}
