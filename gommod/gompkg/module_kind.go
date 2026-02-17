package gompkg

import (
	"github.com/mikeschinkel/go-dt"
)

// ModuleKind classifies the role of a module in Gomion's universe.
type ModuleKind int

const (
	UnspecifiedModuleKind ModuleKind = iota
	LibModuleKind
	ExeModuleKind
	TestModuleKind
)

// String returns the string representation of ModuleKind
func (k ModuleKind) String() string {
	switch k {
	case LibModuleKind:
		return "lib"
	case ExeModuleKind:
		return "exe"
	case TestModuleKind:
		return "test"
	default:
		return "unspecified"
	}
}

// determineModuleKind determines the ModuleKind based on the relative directory
func determineModuleKind(relDir dt.PathSegments) ModuleKind {
	var normalized dt.PathSegments

	normalized = relDir.TrimPrefix("./").ToLower()

	// Check exact matches first
	switch normalized {
	case "test", "tests":
		return TestModuleKind
	case "cmd":
		return ExeModuleKind
	}

	// Check prefixes
	switch {
	case normalized.HasPrefix("test/"):
		return TestModuleKind
	case normalized.HasPrefix("tests/"):
		return TestModuleKind
	case normalized.HasPrefix("cmd/"):
		return ExeModuleKind
	}

	// Default to library
	return LibModuleKind
}


// determineVersioned determines if a module should be versioned based on its kind
func determineVersioned(kind ModuleKind) bool {
	// Test modules are not versioned
	return kind != TestModuleKind
}
