package analyze

import (
	"ghostops/matchIncident"
	"ghostops/parser"
	"ghostops/shared"
	"time"
)

type Stats struct {
	ValidLinesCount   int
	InvalidLinesCount int
	InvalidFieldCount map[string]int
	SeverityCounts    map[string]int
	ServiceCounts     map[string]int
	IncidentStats     map[string]map[string]shared.IncidentStat
}

func NewStats() *Stats {
	return &Stats{
		InvalidFieldCount: make(map[string]int),
		SeverityCounts:    make(map[string]int),
		ServiceCounts:     make(map[string]int),
		IncidentStats:     make(map[string]map[string]shared.IncidentStat),
	}
}

func (s *Stats) Analyze(line string) {
	event, valid := parser.Parser(line)
	if !(valid[0] && valid[1] && valid[2] && valid[3]) {
		s.InvalidLinesCount++
		for i, field := range [...]string{"timestamp", "severity", "service", "message"} {
			if !valid[i] {
				s.InvalidFieldCount[field]++
			}
		}
		return
	}

	s.ValidLinesCount++
	s.SeverityCounts[event.Severity]++
	s.ServiceCounts[event.Service]++
	rule := matchrule.IncidentMatcher(event)
	if rule.IncidentName == "" {
		return
	}

	ts, _ := time.Parse(time.RFC3339, event.Timestamp) // The parser already validated the timestamp.
	ts = ts.UTC()
	services := s.IncidentStats[rule.IncidentName]
	if services == nil {
		services = make(map[string]shared.IncidentStat)
		s.IncidentStats[rule.IncidentName] = services
	}
	stat := services[event.Service]
	if stat.Count == 0 {
		stat = shared.IncidentStat{
			Severity: rule.IncidentSeverity, LogSeverity: make(map[string]int),
			StartTime: ts, LastTime: ts,
		}
	}
	if ts.Before(stat.StartTime) {
		stat.StartTime = ts
	}
	if ts.After(stat.LastTime) {
		stat.LastTime = ts
	}
	stat.Count++
	stat.LogSeverity[event.Severity]++
	services[event.Service] = stat
}
