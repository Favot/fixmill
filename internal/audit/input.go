// Package audit defines the redacted input the fixmill audit LLM call
// receives. It is a distinct type from sentryevent.Payload — the audit
// stage cannot reach user data, request headers/cookies, or frame vars
// because they are not fields on Input.
package audit

import (
	"net/url"
	"regexp"

	"github.com/Favot/fixmill/internal/sentryevent"
)

// Verdict is the audit LLM's verdict on the Sentry event.
type Verdict string

const (
	VerdictFixable    Verdict = "fixable"
	VerdictNeedsHuman Verdict = "needs_human"
	VerdictIgnored    Verdict = "ignored"
)

type Input struct {
	Title          string     `json:"title"`
	Level          string     `json:"level"`
	Platform       string     `json:"platform"`
	Logger         string     `json:"logger"`
	Datetime       string     `json:"datetime"`
	Release        string     `json:"release"`
	Dist           string     `json:"dist"`
	Culprit        string     `json:"culprit"`
	ExceptionType  string     `json:"exception_type,omitempty"`
	ExceptionValue string     `json:"exception_value,omitempty"`
	Fingerprint    []string   `json:"fingerprint,omitempty"`
	Tags           [][]string `json:"tags,omitempty"`
	Frames         []Frame    `json:"frames,omitempty"`
	Request        *Request   `json:"request,omitempty"`
	Contexts       Contexts   `json:"contexts,omitempty"`
	SDK            SDK        `json:"sdk,omitempty"`
}

type Frame struct {
	Filename    string   `json:"filename"`
	Function    string   `json:"function"`
	Lineno      int      `json:"lineno"`
	Colno       int      `json:"colno"`
	InApp       bool     `json:"in_app"`
	ContextLine string   `json:"context_line"`
	PreContext  []string `json:"pre_context,omitempty"`
	PostContext []string `json:"post_context,omitempty"`
	Module      string   `json:"module"`
}

type Request struct {
	Method string `json:"method"`
	URL    string `json:"url"`
}

type Contexts struct {
	Browser ContextInfo `json:"browser,omitempty"`
	OS      ContextInfo `json:"os,omitempty"`
	Device  DeviceInfo  `json:"device,omitempty"`
}

// DeviceInfo on the audit side: Sentry uses "family" for the brand (Mac,
// iPhone) and "model" for the specific model. Both are surfaced under
// "name" so the LLM gets a single human-readable handle.
type DeviceInfo struct {
	Name  string `json:"name,omitempty"`
	Model string `json:"model,omitempty"`
}

type ContextInfo struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type SDK struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

var SensitiveTagRE = regexp.MustCompile(`(?i)token|key|secret|auth|cookie|passw`)

const (
	MaxInAppFrames = 10
	ContextLineMax = 200
	maskedQueryValue = "redacted"
)

// BuildInput projects a validated Sentry payload into the redacted audit
// Input. Sensitive fields are absent on Input — there is nothing to
// forget to strip.
func BuildInput(p sentryevent.Payload) Input {
	e := p.Data.Event
	in := Input{
		Title:       e.Title,
		Level:       e.Level,
		Platform:    e.Platform,
		Logger:      e.Logger,
		Datetime:    e.Datetime,
		Release:     e.Release,
		Dist:        e.Dist,
		Culprit:     e.Culprit,
		Fingerprint: append([]string(nil), e.Fingerprint...),
		Tags:        filterTags(e.Tags),
		Frames:      selectFrames(e),
		Request:     redactRequest(e.Request),
		Contexts: Contexts{
			Browser: ContextInfo{Name: e.Contexts.Browser.Name, Version: e.Contexts.Browser.Version},
			OS:      ContextInfo{Name: e.Contexts.OS.Name, Version: e.Contexts.OS.Version},
			Device:  DeviceInfo{Name: e.Contexts.Device.Family, Model: e.Contexts.Device.Model},
		},
		SDK: SDK{Name: e.SDK.Name, Version: e.SDK.Version},
	}
	if e.Exception != nil && len(e.Exception.Values) > 0 {
		v := e.Exception.Values[0]
		in.ExceptionType = v.Type
		in.ExceptionValue = v.Value
	}
	return in
}

func filterTags(tags [][]string) [][]string {
	if len(tags) == 0 {
		return nil
	}
	out := make([][]string, 0, len(tags))
	for _, kv := range tags {
		if len(kv) < 2 || SensitiveTagRE.MatchString(kv[0]) {
			continue
		}
		out = append(out, kv[:2])
	}
	return out
}

// selectFrames keeps at most MaxInAppFrames in-app frames plus the first
// non-in-app frame. Sentry sends frames leaf-first (error site at index 0);
// we drop excess frames from the END of the slice (oldest callers), keeping
// the error site and the most relevant top-of-stack frames visible.
func selectFrames(e sentryevent.Event) []Frame {
	if e.Exception == nil || len(e.Exception.Values) == 0 {
		return nil
	}
	frames := e.Exception.Values[0].Stacktrace.Frames
	if len(frames) == 0 {
		return nil
	}

	var firstNonInApp *sentryevent.Frame
	var inApp []sentryevent.Frame
	for _, f := range frames {
		if !f.InApp && firstNonInApp == nil {
			cp := f
			firstNonInApp = &cp
			continue
		}
		if f.InApp {
			inApp = append(inApp, f)
		}
	}
	if len(inApp) > MaxInAppFrames {
		inApp = inApp[:MaxInAppFrames]
	}

	out := make([]Frame, 0, len(inApp)+1)
	for _, f := range inApp {
		out = append(out, projectFrame(f))
	}
	if firstNonInApp != nil {
		out = append(out, projectFrame(*firstNonInApp))
	}
	return out
}

func projectFrame(f sentryevent.Frame) Frame {
	return Frame{
		Filename:    f.Filename,
		Function:    f.Function,
		Lineno:      f.Lineno,
		Colno:       f.Colno,
		InApp:       f.InApp,
		ContextLine: truncateRunes(f.ContextLine, ContextLineMax),
		PreContext:  trimAll(f.PreContext, ContextLineMax),
		PostContext: trimAll(f.PostContext, ContextLineMax),
		Module:      f.Module,
	}
}

// truncateRunes caps s at max runes without splitting a multi-byte rune.
func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == max {
			return s[:i]
		}
		count++
	}
	return s
}

func trimAll(ss []string, max int) []string {
	if len(ss) == 0 {
		return nil
	}
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		out = append(out, truncateRunes(s, max))
	}
	return out
}

// redactRequest keeps method and URL with query VALUES masked. Keys kept
// so the LLM still sees shape ("?token=...&plan=...").
func redactRequest(r *sentryevent.Request) *Request {
	if r == nil {
		return nil
	}
	return &Request{Method: r.Method, URL: maskURLQuery(r.URL)}
}

func maskURLQuery(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery == "" {
		return raw
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return raw
	}
	values := url.Values{}
	for k := range q {
		values.Set(k, maskedQueryValue)
	}
	u.RawQuery = values.Encode()
	return u.String()
}