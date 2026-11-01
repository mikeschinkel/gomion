package goutils

import "errors"

// Verification errors
var (
	ErrVerification      = errors.New("verification")
	ErrTidy              = errors.New("tidy failed")
	ErrVet               = errors.New("vet failed")
	ErrTest              = errors.New("test failed")
	ErrLint              = errors.New("lint failed")
	ErrGopls             = errors.New("gopls failed")
	ErrToolTimeout       = errors.New("tool timeout")
	ErrToolNotFound      = errors.New("tool not found")
	ErrToolExecution     = errors.New("tool execution failed")
	ErrCacheClean        = errors.New("cache clean")
	ErrToolchainMismatch = errors.New("toolchain mismatch")
)

// Module errors
var (
	ErrModuleNotFound = errors.New("module not found")
	ErrInvalidModule  = errors.New("invalid module")
	ErrImportScan     = errors.New("import scan failed")
)

// Replace directive errors
var (
	ErrReplaceClassification = errors.New("replace classification failed")
)
