package test

import (
	"os"
	"path/filepath"
	"runtime"
)

// GetProjectRoot finds the project root directory
// This function uses the location of the caller as the starting point
func GetProjectRoot() string {
	// Get the directory of the file that called this function
	// skip=1 means we get the caller of this function, not this function itself
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		// Fallback to current directory
		dir, _ := os.Getwd()
		return dir
	}

	// Get the directory containing the file
	dir := filepath.Dir(filename)

	// Navigate up until we find go.mod
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "."
}
