package integration_tests

import (
	"os"
	"path/filepath"
	"testing"
)

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	absPath := filepath.Join(getTestdataDir(t), filepath.Base(path))
	data, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatalf("failed to read test file %s: %v", path, err)
	}
	return string(data)
}

func getTestdataDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "testdata")
}
