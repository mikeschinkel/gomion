package gompkg

// Replace with dtx.StringBuilder once dtx releases compatible version

import (
	"fmt"
	"strings"
)

type StringBuilder struct {
	strings.Builder
}

func NewStringBuilder() StringBuilder {
	return StringBuilder{
		Builder: strings.Builder{},
	}
}

func (sb *StringBuilder) WriteStringf(format string, args ...any) {
	_, _ = fmt.Fprintf(sb, format, args...)
}
