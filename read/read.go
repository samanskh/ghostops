package read

import (
	"bufio"
	"fmt"
	"os"
)

type LineAnalyzer interface {
	Analyze(line string)
}

func ReadFile(path string, analyzer LineAnalyzer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	lineNumber := 1
	for scanner.Scan() {
		analyzer.Analyze(scanner.Text())
		lineNumber++
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s, line %d: %w", path, lineNumber, err)
	}
	return nil
}
