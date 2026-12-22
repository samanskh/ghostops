package humanread

import (
	"fmt"
	"ghostops/analyze"
	"ghostops/shared"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

func mostCommonSeverity(counts map[string]int) string {
	var maxKey string
	var maxCount int
	for severity, count := range counts {
		if count > maxCount || (count == maxCount && shared.SeverityRank(severity) > shared.SeverityRank(maxKey)) {
			maxKey = severity
			maxCount = count
		}
	}
	return maxKey
}

func HumanRead(w io.Writer, stats analyze.Stats) error {
	var report strings.Builder
	fmt.Fprintf(&report, "Valid lines: %d\nMalformed lines: %d\n", stats.ValidLinesCount, stats.InvalidLinesCount)
	if stats.InvalidLinesCount != 0 {
		for _, field := range [...]string{"timestamp", "severity", "service", "message"} {
			fmt.Fprintf(&report, "  Invalid %s: %d\n", field, stats.InvalidFieldCount[field])
		}
	}

	fmt.Fprintln(&report, "\nSeverity counts")
	for _, severity := range [...]string{"INFO", "WARN", "ERROR", "FATAL"} {
		fmt.Fprintf(&report, "  %s: %d\n", severity, stats.SeverityCounts[severity])
	}

	fmt.Fprintln(&report, "\nService counts")
	for _, service := range slices.Sorted(maps.Keys(stats.ServiceCounts)) {
		fmt.Fprintf(&report, "  %s: %d\n", service, stats.ServiceCounts[service])
	}

	fmt.Fprintln(&report, "\nIncidents")
	if len(stats.IncidentStats) == 0 {
		fmt.Fprintln(&report, "  None")
	}
	for _, incident := range slices.Sorted(maps.Keys(stats.IncidentStats)) {
		services := stats.IncidentStats[incident]
		for _, service := range slices.Sorted(maps.Keys(services)) {
			stat := services[service]
			fmt.Fprintf(&report, "  %s | %s | %s | entries: %d | most common: %s\n",
				incident, service, stat.Severity, stat.Count, mostCommonSeverity(stat.LogSeverity))
			fmt.Fprintf(&report, "    %s to %s\n", stat.StartTime.Format(time.RFC3339Nano), stat.LastTime.Format(time.RFC3339Nano))
		}
	}
	_, err := io.WriteString(w, report.String())
	return err
}
