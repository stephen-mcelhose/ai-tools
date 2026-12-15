package tracker

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// MaxTitleRunes caps rendered GitHub issue titles so long patterns stay readable.
	MaxTitleRunes = 120
	// MaxLabelChars is GitHub's hard maximum length for repository label names.
	MaxLabelChars = 50
)

// Slots defines the well-known template slots plus an extensible Extra map.
type Slots struct {
	Summary     string            `json:"summary"`
	Fingerprint string            `json:"fingerprint"`
	Pattern     string            `json:"pattern"`
	Source      string            `json:"source,omitempty"`
	Environment string            `json:"environment,omitempty"`
	Sample      string            `json:"sample,omitempty"`
	Count       int               `json:"count,omitempty"`
	Repro       string            `json:"repro,omitempty"`
	Expected    string            `json:"expected,omitempty"`
	Actual      string            `json:"actual,omitempty"`
	Notes       string            `json:"notes,omitempty"`
	Extra       map[string]string `json:"extra,omitempty"`
}

// BuildSlots merges config defaults, cluster data, and explicit overrides into Slots.
// Precedence (lowest to highest): cfg defaults -> cluster/sample -> overrides.
func BuildSlots(cluster Cluster, cfg Config, overrides map[string]string) Slots {
	s := Slots{
		Fingerprint: strings.TrimSpace(cluster.Fingerprint),
		Pattern:     strings.TrimSpace(cluster.Pattern),
		Summary:     strings.TrimSpace(cluster.Pattern),
		Source:      firstNonEmpty(cluster.Sample.Source, cfg.Source),
		Environment: firstNonEmpty(cluster.Sample.Environment, cfg.Environment),
		Sample:      strings.TrimSpace(cluster.Sample.Message),
		Count:       cluster.Count,
		Repro:       strings.TrimSpace(cluster.Sample.Repro),
		Expected:    strings.TrimSpace(cluster.Sample.Expected),
		Actual:      firstNonEmpty(cluster.Sample.Actual, cluster.Sample.Message),
		Notes:       strings.TrimSpace(cluster.Sample.Notes),
		Extra:       map[string]string{},
	}

	applySlotMap(&s, cfg.DefaultSlots, false)
	applySlotMap(&s, cluster.Sample.Extra, true)
	applySlotMap(&s, overrides, true)

	if s.Summary == "" {
		s.Summary = firstNonEmpty(s.Pattern, s.Sample, s.Fingerprint)
	}
	if len(s.Extra) == 0 {
		s.Extra = nil
	}
	return s
}

func applySlotMap(s *Slots, values map[string]string, overwrite bool) {
	for rawKey, rawVal := range values {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		val := strings.TrimSpace(rawVal)
		if key == "" || val == "" {
			continue
		}
		assignWellKnownSlot(s, key, val, overwrite)
	}
}

func assignWellKnownSlot(s *Slots, key, val string, overwrite bool) {
	set := func(dst *string) {
		if overwrite || *dst == "" {
			*dst = val
		}
	}
	switch key {
	case "summary":
		set(&s.Summary)
	case "fingerprint":
		set(&s.Fingerprint)
	case "pattern":
		set(&s.Pattern)
	case "source":
		set(&s.Source)
	case "environment", "env":
		set(&s.Environment)
	case "sample":
		set(&s.Sample)
	case "repro":
		set(&s.Repro)
	case "expected":
		set(&s.Expected)
	case "actual":
		set(&s.Actual)
	case "notes":
		set(&s.Notes)
	default:
		if overwrite || s.Extra[key] == "" {
			s.Extra[key] = val
		}
	}
}

// FingerprintLabel formats the deterministic deduplication label while staying
// within GitHub's 50-character label limit.
func FingerprintLabel(prefix, fingerprint string) string {
	fp := strings.TrimSpace(fingerprint)
	if fp == "" {
		return ""
	}
	suffix := "fingerprint:" + fp
	p := strings.Trim(strings.TrimSpace(prefix), ":")
	if p == "" {
		return truncateChars(suffix, MaxLabelChars)
	}
	full := p + ":" + suffix
	if len(full) <= MaxLabelChars {
		return full
	}
	avail := MaxLabelChars - len(suffix) - 1
	if avail <= 0 {
		return truncateChars(suffix, MaxLabelChars)
	}
	return strings.TrimRight(p[:avail], ":-") + ":" + suffix
}

// FormatTitle formats a concise, deterministic issue title from Slots and an optional prefix.
func FormatTitle(titlePrefix string, slots Slots) string {
	summary := firstNonEmpty(slots.Summary, slots.Pattern, slots.Fingerprint)
	var b strings.Builder
	if p := strings.TrimSpace(titlePrefix); p != "" {
		b.WriteString(p)
		b.WriteByte(' ')
	}
	if src := strings.TrimSpace(slots.Source); src != "" {
		b.WriteString(src)
		b.WriteString(": ")
	}
	b.WriteString(summary)
	return truncateRunes(strings.TrimSpace(b.String()), MaxTitleRunes)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes-1]) + "…"
}

func truncateChars(s string, maxChars int) string {
	if maxChars <= 0 || len(s) <= maxChars {
		return s
	}
	return fmt.Sprintf("%s", s[:maxChars])
}
