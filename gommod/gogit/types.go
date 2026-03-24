package gogit

import (
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// ModulesMapByModulePathByRepoDir maps repo directories to their module maps
type ModulesMapByModulePathByRepoDir = map[goutils.RepoDir]goutils.ModuleMapByModulePath

// RepoDirsByModuleDir maps module directories to their repo directories
type RepoDirsByModuleDir = *dtx.OrderedMap[goutils.ModuleDir, goutils.RepoDir]
