//go:build test

package gomcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// VerifyCallbacks exposes verifyCallbacks to gomcmds/test
func VerifyCallbacks(w cliutil.Writer, jsonOut, stream bool) (func(goutils.ToolResult), func(string, string)) {
	return verifyCallbacks(w, jsonOut, stream)
}
