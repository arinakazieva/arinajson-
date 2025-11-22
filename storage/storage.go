package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"arinajson/library"
)

// загружает всю библиотеку из JSON файла
func LoadLibraryFromJSON(filename string) (*library.Library, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var lib library.Library
	err = json.Unmarshal(data, &lib)
	if err != nil {
		return nil, err
	}

	return &lib, nil
}

// сохраняет всю библиотеку в JSON файл
func SaveLibraryToJSON(filename string, lib *library.Library) error {
	dir := filepath.Dir(filename)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(lib, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
