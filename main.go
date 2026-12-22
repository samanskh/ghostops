package main

import (
	"fmt"
	"ghostops/analyze"
	"ghostops/humanRead"
	"ghostops/read"
	"ghostops/writeJson"
	"io"
	"os"
	"strings"
)

const usage = "Usage: ghostops <log-file> [-o <report.json>]"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		if _, err := fmt.Fprintln(stdout, usage); err != nil {
			fmt.Fprintf(stderr, "ghostops: print help: %v\n", err)
			return 1
		}
		return 0
	}
	if (len(args) != 1 && (len(args) != 3 || args[1] != "-o" || args[2] == "")) || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	inputPath := args[0]
	stats := analyze.NewStats()
	if err := read.ReadFile(inputPath, stats); err != nil {
		fmt.Fprintf(stderr, "ghostops: read log: %v\n", err)
		return 1
	}
	if len(args) == 3 {
		if err := writejson.WriteJson(*stats, args[2], inputPath); err != nil {
			fmt.Fprintf(stderr, "ghostops: write JSON: %v\n", err)
			return 1
		}
	}
	if err := humanread.HumanRead(stdout, *stats); err != nil {
		fmt.Fprintf(stderr, "ghostops: print report: %v\n", err)
		return 1
	}
	return 0
}
