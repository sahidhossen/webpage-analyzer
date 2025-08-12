package utils

import (
	"strings"
	"testing"
)

// testWriter sends logs to t.Log
type TestWriter struct {
	T *testing.T
}

func (tw TestWriter) Write(p []byte) (n int, err error) {
	tw.T.Log(strings.TrimSpace(string(p)))
	return len(p), nil
}
