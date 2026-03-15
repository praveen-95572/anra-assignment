package core

import "task-api/pkg/errpkg"

var (
	ErrInvalidrequest = errpkg.New("Invalid request")
	ErrInvalidTitle   = errpkg.New("Invalid Title")
	ErrInvalidStatus  = errpkg.New("Invalid Status")
)
