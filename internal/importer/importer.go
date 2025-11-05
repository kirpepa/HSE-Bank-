package importer

import (
	"encoding/json"
	"errors"
	"os"

	"hsebank/internal/domain"
)

var ErrNotFound = errors.New("not found")

type Importer interface {
	Parse([]byte) (interface{}, error)
}

func ImportFromFile(path string, impl Importer) (interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return impl.Parse(data)
}

type JSONImporter struct{}

func (j *JSONImporter) Parse(b []byte) (interface{}, error) {
	var data domain.ExportData
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, err
	}
	return data, nil
}

type JSONExporter struct{}

func (j *JSONExporter) Export(data domain.ExportData, filename string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, jsonData, 0644)
}

// Функция для проверки существования файла
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

var ErrNotImplemented = errors.New("not implemented: exporter/importer extension point")
