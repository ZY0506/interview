package matcher

// Rule represents a single fingerprint matching rule.
type Rule struct {
	Protocol       string  `json:"protocol"`
	Product        string  `json:"product"`
	VersionExtract string  `json:"version_extract,omitempty"`
	OsExtract      string  `json:"os_extract,omitempty"`
	Pattern        string  `json:"pattern"`
	Confidence     float64 `json:"confidence"`
	Priority       int     `json:"priority"`
}
