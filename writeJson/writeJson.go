package writejson

import (
	"encoding/json"
	"fmt"
	"ghostops/analyze"
	"os"
	"path/filepath"
)

func WriteJson(stats analyze.Stats, path string, inputPath string) error {
	input, err := os.Stat(inputPath)
	if err != nil {
		return err
	}
	output, err := os.Stat(path)
	if err == nil && os.SameFile(input, output) {
		return fmt.Errorf("output path %q points to the input log", path)
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".ghostops-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	encodeErr := enc.Encode(stats)
	closeErr := f.Close()
	if encodeErr != nil {
		return fmt.Errorf("encode stats: %w", encodeErr)
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
