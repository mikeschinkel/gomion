package gompkg

import (
	"errors"
)

// Layer sentinels
var (
	ErrCommand  = errors.New("command")
	ErrScan     = errors.New("scan")
	ErrInit     = errors.New("init")
	ErrRequires = errors.New("requires")
	ErrTree     = errors.New("tree")
	ErrProject  = errors.New("project")
	ErrModspec  = errors.New("modspec")
)

// Category sentinels
var (
	ErrRepoRoot       = errors.New("repo root")
	ErrParsing        = errors.New("parsing")
	ErrGrouping       = errors.New("grouping")
	ErrInitialization = errors.New("initialization")
	ErrFileOperation  = errors.New("error during file operation")
	ErrSerialization  = errors.New("serialization")
	ErrInvalidFlags   = errors.New("invalid flags")
	ErrMarkerNotFound = errors.New("marker not found")
	ErrFileWrite      = errors.New("file write")
	ErrDuplicate      = errors.New("duplicate")
	ErrConfigLoad     = errors.New("config load")
	ErrConfigSave     = errors.New("config save")
	ErrApplyIgnores   = errors.New("apply ignores")

	// ErrAlreadyManaged indicates a repository is already managed by Gomion
	ErrAlreadyManaged = errors.New("already managed")
)

var ErrCannotExtractModulePath = errors.New("cannot extract module path")

var ErrNoRepoRoot = errors.New("no repository root")

var ErrGoModuleNameNotParsed = errors.New("name for Go module not parsed")
var ErrNotImplemented = errors.New("not implemented")

//goland:noinspection GoErrorStringFormat
var ErrGoModuleNotFound = errors.New("Go module not found")

// Recommendation errors
var (
	ErrRecommendationRequest = errors.New("recommendation request")
	ErrRecommendationParsing = errors.New("recommendation response parsing")
	ErrNoJSON                = errors.New("no JSON in response")
	ErrInvalidJSON           = errors.New("invalid JSON")
)

// Commit plan errors
var (
	// ErrInvalidCommitPlan indicates the commit plan data is invalid
	ErrInvalidCommitPlan = errors.New("invalid commit plan")
	ErrInvalidField      = errors.New("invalid field")

	// ErrFailedToParseCommitPlan indicates failure to parse commit plan
	ErrFailedToParseCommitPlan = errors.New("failed to parse commit plan")
	ErrFailedToParseModulePath = errors.New("failed to parse module path")

	// ErrInvalidFileIntent indicates an invalid file intent value

)

// ErrInvalidCommitReview indicates the commit review data is invalid
var ErrInvalidCommitReview = errors.New("invalid commit review")

// ErrInvalidBatchSource indicates an invalid batch source value
var ErrInvalidBatchSource = errors.New("invalid batch source")

// Dependency cascade errors
var (
	ErrCascadeUpdate = errors.New("cascade update")
)

// Require check errors
var (
	ErrRequireCheck = errors.New("require check")
)

