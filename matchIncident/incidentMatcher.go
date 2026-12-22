package matchrule

import (
	"ghostops/keyword"
	"ghostops/shared"
)

func IncidentMatcher(line shared.Line) shared.Incident {
	messageKeywords := keyword.KeywordFinder(line.Message)
	for _, incident := range shared.Incidents {
		if shared.SeverityRank(line.Severity) < shared.SeverityRank(incident.MinLogSeverity) {
			continue
		}
		count := 0
		for word := range incident.Keywords {
			if messageKeywords[word] {
				count++
			}
		}
		if count == len(incident.Keywords) {
			return incident
		}
	}
	return shared.Incident{}
}
