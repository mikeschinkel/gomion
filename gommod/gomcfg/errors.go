package gomcfg

import (
	"errors"
)

// ErrFailedToSaveCommitPlan indicates failure to save commit plan
var ErrFailedToSaveCommitPlan = errors.New("failed to save commit plan")

// Repo config errors
var (
	ErrFailedToLoadRepoConfig  = errors.New("failed to load repo config")
	ErrFailedToParseRepoConfig = errors.New("failed to parse repo config")
	ErrFailedToSaveRepoConfig  = errors.New("failed to save repo config")
)
