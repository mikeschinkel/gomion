package gogit

import "errors"

var ErrNoRepoFoundForGoModule = errors.New("no repo found for Go module")

var ErrModulesNotFoundForRepo = errors.New("modules not found for repository")
