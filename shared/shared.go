package shared

import "time"

type Line struct {
	Timestamp string
	Severity  string
	Service   string
	Message   string
}

type Incident struct {
	IncidentName     string
	Keywords         map[string]bool
	IncidentSeverity string
	MinLogSeverity   string
}

type IncidentStat struct {
	Count       int
	LogSeverity map[string]int
	Severity    string
	StartTime   time.Time
	LastTime    time.Time
}

var Incidents = []Incident{
	{
		IncidentName:     "DB_POOL_EXHAUSTED",
		Keywords:         map[string]bool{"database": true, "connection": true, "pool": true, "exhausted": true},
		IncidentSeverity: "CRITICAL",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "DB_CONNECTION_FAILURE",
		Keywords:         map[string]bool{"failed": true, "connect": true, "database": true},
		IncidentSeverity: "HIGH",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "PAYMENT_GATEWAY_TIMEOUT",
		Keywords:         map[string]bool{"payment": true, "gateway": true, "timeout": true},
		IncidentSeverity: "HIGH",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "PAYMENT_GATEWAY_502",
		Keywords:         map[string]bool{"payment": true, "gateway": true, "502": true},
		IncidentSeverity: "HIGH",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "SQL_SYNTAX_ERROR",
		Keywords:         map[string]bool{"sql": true, "syntax": true, "error": true},
		IncidentSeverity: "HIGH",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "NULL_POINTER_EXCEPTION",
		Keywords:         map[string]bool{"nullpointerexception": true},
		IncidentSeverity: "HIGH",
		MinLogSeverity:   "ERROR",
	},
	{
		IncidentName:     "DB_POOL_THRESHOLD",
		Keywords:         map[string]bool{"database": true, "connection": true, "pool": true, "threshold": true},
		IncidentSeverity: "MEDIUM",
		MinLogSeverity:   "WARN",
	},
	{
		IncidentName:     "HIGH_MEMORY_USAGE",
		Keywords:         map[string]bool{"high": true, "memory": true, "usage": true},
		IncidentSeverity: "MEDIUM",
		MinLogSeverity:   "WARN",
	},
	{
		IncidentName:     "RATE_LIMIT_WARNING",
		Keywords:         map[string]bool{"rate": true, "limit": true},
		IncidentSeverity: "MEDIUM",
		MinLogSeverity:   "WARN",
	},
	{
		IncidentName:     "DEPRECATED_API_USAGE",
		Keywords:         map[string]bool{"deprecated": true, "api": true},
		IncidentSeverity: "LOW",
		MinLogSeverity:   "WARN",
	},
}

func SeverityRank(severity string) int {
	switch severity {
	case "INFO":
		return 1
	case "WARN":
		return 2
	case "ERROR":
		return 3
	case "FATAL":
		return 4
	default:
		return 0
	}
}
