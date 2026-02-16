package utils

import (
	"os"
	"path/filepath"
)

// Возвращает путь к корню проекта
func GetProjectRoot() string {
	wd, _ := os.Getwd()

	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}

		parent := filepath.Dir(wd)

		if parent == wd {
			panic("go.mod not found — cannot determine project root")
		}
		wd = parent
	}
}

// Возвращает путь к файлу в testdata
func GetTestDataFile(filename string) string {
	return filepath.Join(GetProjectRoot(), "testdata", filename)
}
