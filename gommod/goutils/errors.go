package goutils

import "errors"

// Verification errors
var (
	ErrVerification  = errors.New("verification")
	ErrTidy          = errors.New("tidy failed")
	ErrVet           = errors.New("vet failed")
	ErrTest          = errors.New("test failed")
	ErrLint          = errors.New("lint failed")
	ErrToolTimeout   = errors.New("tool timeout")
	ErrToolNotFound  = errors.New("tool not found")
	ErrToolExecution = errors.New("tool execution failed")
)

// Module errors
var (
	ErrModuleNotFound = errors.New("module not found")
	ErrInvalidModule  = errors.New("invalid module")
)
