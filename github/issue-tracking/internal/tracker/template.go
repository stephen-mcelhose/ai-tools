package tracker

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"text/template"
)

const defaultBodyTemplate = `## Summary
{{.Summary}}
{{- if .Source}}

- **Source:** {{code .Source}}
{{- end}}
{{- if .Environment}}
- **Environment:** {{code .Environment}}
{{- end}}
{{- if .Fingerprint}}
- **Fingerprint:** {{code .Fingerprint}}
{{- end}}
{{- if .Pattern}}
- **Pattern:** {{code .Pattern}}
{{- end}}
{{- if gt .Count 0}}
- **Occurrences:** {{.Count}}
{{- end}}
{{- if .Repro}}

## Steps to Reproduce
{{.Repro}}
{{- end}}
{{- if .Expected}}

## Expected Behavior
{{.Expected}}
{{- end}}
{{- if .Actual}}

## Actual Behavior
` + "```text\n{{.Actual}}\n```" + `
{{- end}}
{{- if .Notes}}

## Additional Notes
{{.Notes}}
{{- end}}
{{- if .Extra}}

## Context
{{- range $k, $v := .Extra}}
- **{{$k}}:** {{$v}}
{{- end}}
{{- end}}
`

// TemplateRenderer renders issue titles, bodies, and labels from well-known Slots.
type TemplateRenderer struct {
	titlePrefix string
	labelPrefix string
	baseLabels  []string
	bodyTmpl    *template.Template
}

// NewTemplateRenderer builds a renderer with either the built-in default template
// or a custom Go text/template string when customBodyTmpl is non-empty.
func NewTemplateRenderer(titlePrefix, labelPrefix string, baseLabels []string, customBodyTmpl string) (*TemplateRenderer, error) {
	src := defaultBodyTemplate
	if strings.TrimSpace(customBodyTmpl) != "" {
		src = customBodyTmpl
	}
	tmpl, err := template.New("issue").Funcs(template.FuncMap{
		"code": func(s string) string { return "`" + s + "`" },
	}).Parse(src)
	if err != nil {
		return nil, fmt.Errorf("tracker: parse issue template: %w", err)
	}
	return &TemplateRenderer{
		titlePrefix: titlePrefix,
		labelPrefix: labelPrefix,
		baseLabels:  slices.Clone(baseLabels),
		bodyTmpl:    tmpl,
	}, nil
}

// Render produces a RenderedIssue from Slots, including the deterministic fingerprint label.
func (r *TemplateRenderer) Render(slots Slots) (RenderedIssue, error) {
	var buf bytes.Buffer
	if err := r.bodyTmpl.Execute(&buf, slots); err != nil {
		return RenderedIssue{}, fmt.Errorf("tracker: render issue body: %w", err)
	}

	labels := make([]string, 0, len(r.baseLabels)+1)
	for _, l := range r.baseLabels {
		if trimmed := strings.TrimSpace(l); trimmed != "" && !slices.Contains(labels, trimmed) {
			labels = append(labels, trimmed)
		}
	}
	if fpLabel := FingerprintLabel(r.labelPrefix, slots.Fingerprint); fpLabel != "" && !slices.Contains(labels, fpLabel) {
		labels = append(labels, fpLabel)
	}

	return RenderedIssue{
		Title:  FormatTitle(r.titlePrefix, slots),
		Body:   strings.TrimSpace(buf.String()) + "\n",
		Labels: labels,
	}, nil
}
