package matcher

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/ZY0506/interview/internal/model"
)

type compiledRule struct {
	rule      Rule
	patternRe *regexp.Regexp
	versionRe *regexp.Regexp
	osRe      *regexp.Regexp
}

// Engine holds all compiled fingerprint rules and performs matching.
type Engine struct {
	rules []compiledRule
}

// NewEngine loads rules from a JSON file and compiles them.
func NewEngine(rulesPath string) (*Engine, error) {
	data, err := os.ReadFile(rulesPath)
	if err != nil {
		return nil, fmt.Errorf("read rules file: %w", err)
	}

	var rules []Rule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("parse rules: %w", err)
	}

	e := &Engine{}
	for _, r := range rules {
		cr := compiledRule{rule: r}

		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("compile pattern %q: %w", r.Pattern, err)
		}
		cr.patternRe = re

		if r.VersionExtract != "" {
			vre, err := regexp.Compile(r.VersionExtract)
			if err != nil {
				return nil, fmt.Errorf("compile version extract %q: %w", r.VersionExtract, err)
			}
			cr.versionRe = vre
		}

		if r.OsExtract != "" {
			ore, err := regexp.Compile(r.OsExtract)
			if err != nil {
				return nil, fmt.Errorf("compile os extract %q: %w", r.OsExtract, err)
			}
			cr.osRe = ore
		}

		e.rules = append(e.rules, cr)
	}

	return e, nil
}

// Match runs a single input item through all rules and returns the best match.
func (e *Engine) Match(item model.InputItem) model.Result {
	result := model.Result{
		IP:       item.IP,
		Port:     item.Port,
		Protocol: "unknown",
	}

	banner := item.Banner

	var best *compiledRule
	bestScore := 0

	for _, cr := range e.rules {
		loc := cr.patternRe.FindStringSubmatchIndex(banner)
		if loc == nil {
			continue
		}
		// Higher priority (lower number) = better match. If tie, higher confidence wins.
		score := cr.rule.Priority * -1000
		if cr.rule.Confidence > 0 {
			score += int(cr.rule.Confidence * 100)
		}
		if best == nil || score > bestScore {
			best = &cr
			bestScore = score
		}
	}

	if best == nil {
		// Check protocol by port as fallback
		result.Protocol = matchByPort(item.Port, banner)
		return result
	}

	result.Protocol = best.rule.Protocol
	result.Product = best.rule.Product
	result.Confidence = best.rule.Confidence

	if best.versionRe != nil {
		if m := best.versionRe.FindStringSubmatch(banner); len(m) >= 2 {
			result.Version = m[1]
		}
	}

	if best.osRe != nil {
		if m := best.osRe.FindStringSubmatch(banner); len(m) >= 2 {
			result.OsHint = m[1]
		}
	}

	return result
}

// MatchBatch processes a slice of input items and returns results.
func (e *Engine) MatchBatch(items []model.InputItem) []model.Result {
	results := make([]model.Result, 0, len(items))
	for _, item := range items {
		results = append(results, e.Match(item))
	}
	return results
}

// matchByPort provides a fallback protocol detection based on well-known port numbers.
// This helps when no regex pattern matches but the port is recognizable.
func matchByPort(port int, banner string) string {
	// Only use port-based detection when the port is very specific
	switch {
	case port == 22 && strings.Contains(banner, "SSH"):
		return "SSH"
	case port == 3306 && strings.Contains(banner, "\x0a"):
		return "MySQL"
	case port == 6379:
		return "Redis"
	default:
		return "unknown"
	}
}
