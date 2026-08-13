// Package sentryevent defines the typed shape of the Sentry event_alert
// webhook payload ingested by fixmill, plus the validation rules the rest
// of the pipeline depends on. The redacted view lives in internal/audit.
package sentryevent

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

// Test fixture shared with the audit package's tests.

type Payload struct {
	Action       string       `json:"action"`
	Installation Installation `json:"installation"`
	Actor        Actor        `json:"actor"`
	Data         Data         `json:"data"`
}

type Installation struct {
	UUID string `json:"uuid"`
}

type Actor struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Data struct {
	Event Event `json:"event"`
}

// Event is the Sentry event embedded under data.event. Field set mirrors
// the documented webhook payload (research/sentry-facts.md §1).
type Event struct {
	EventID     string         `json:"event_id"`
	IssueID     string         `json:"issue_id"`
	Project     int            `json:"project"`
	Title       string         `json:"title"`
	Level       string         `json:"level"`
	Platform    string         `json:"platform"`
	Culprit     string         `json:"culprit"`
	Logger      string         `json:"logger"`
	Message     string         `json:"message"`
	Datetime    string         `json:"datetime"`
	Timestamp   float64        `json:"timestamp"`
	Received    float64        `json:"received"`
	Type        string         `json:"type"`
	Release     string         `json:"release"`
	Dist        string         `json:"dist"`
	Fingerprint []string       `json:"fingerprint"`
	Hashes      []string       `json:"hashes"`
	Tags        [][]string     `json:"tags"`
	Metadata    map[string]any `json:"metadata"`
	Contexts    Contexts       `json:"contexts"`
	SDK         SDK            `json:"sdk"`
	Request     *Request       `json:"request,omitempty"`
	User        *User          `json:"user,omitempty"`
	Exception   *Exception     `json:"exception,omitempty"`
}

type Contexts struct {
	Browser ContextInfo    `json:"browser"`
	OS      ContextInfo    `json:"os"`
	Device  DeviceInfo     `json:"device"`
	Trace   *TraceContext  `json:"trace,omitempty"`
	Other   map[string]any `json:"-"`
}

type ContextInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// DeviceInfo mirrors Sentry's device context shape (family + model).
type DeviceInfo struct {
	Family string `json:"family"`
	Model  string `json:"model"`
}

type TraceContext struct {
	TraceID string `json:"trace_id"`
	SpanID  string `json:"span_id"`
}

type SDK struct {
	Name         string       `json:"name"`
	Version      string       `json:"version"`
	Integrations []string     `json:"integrations"`
	Packages     []SDKPackage `json:"packages"`
}

type SDKPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Request struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Query   [][]string        `json:"query"`
	Headers [][]string        `json:"headers"`
	Cookies map[string]string `json:"cookies"`
	Env     map[string]string `json:"env"`
	Data    map[string]any    `json:"data"`
}

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	IPAddress string `json:"ip_address"`
	Username  string `json:"username"`
}

type Exception struct {
	Values []ExceptionValue `json:"values"`
}

type ExceptionValue struct {
	Type       string     `json:"type"`
	Value      string     `json:"value"`
	Module     string     `json:"module"`
	ThreadID   int64      `json:"thread_id"`
	Stacktrace Stacktrace `json:"stacktrace"`
}

type Stacktrace struct {
	Frames []Frame `json:"frames"`
}

// Frame mirrors Sentry's frame shape. Vars and Data.OrigInApp are kept on
// the payload because the GitHub issue body still uses them (escaped per
// spec §7); the audit Input drops them — see internal/audit.
type Frame struct {
	Filename    string         `json:"filename"`
	AbsPath     string         `json:"abs_path"`
	Function    string         `json:"function"`
	Lineno      int            `json:"lineno"`
	Colno       int            `json:"colno"`
	InApp       bool           `json:"in_app"`
	ContextLine string         `json:"context_line"`
	PreContext  []string       `json:"pre_context"`
	PostContext []string       `json:"post_context"`
	Module      string         `json:"module"`
	Vars        map[string]any `json:"vars"`
	Data        FrameData      `json:"data"`
}

type FrameData struct {
	OrigInApp bool `json:"orig_in_app"`
}

// ErrInvalidPayload wraps any validation failure on a decoded webhook body.
var ErrInvalidPayload = errors.New("sentryevent: invalid payload")

var eventIDRE = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Validate enforces the structural invariants the rest of fixmill depends
// on: a triggered event_alert with a well-formed event_id, issue_id, and
// positive project ID.
func (p Payload) Validate() error {
	if p.Action != "triggered" {
		return fmt.Errorf("%w: action %q is not \"triggered\"", ErrInvalidPayload, p.Action)
	}
	e := p.Data.Event
	switch {
	case e.EventID == "":
		return fmt.Errorf("%w: empty event_id", ErrInvalidPayload)
	case !eventIDRE.MatchString(e.EventID):
		return fmt.Errorf("%w: event_id %q must be 32 lowercase hex chars", ErrInvalidPayload, e.EventID)
	case e.IssueID == "":
		return fmt.Errorf("%w: empty issue_id", ErrInvalidPayload)
	case !isDigits(e.IssueID):
		return fmt.Errorf("%w: issue_id %q must be numeric", ErrInvalidPayload, e.IssueID)
	case e.Title == "":
		return fmt.Errorf("%w: empty title", ErrInvalidPayload)
	case e.Project <= 0:
		return fmt.Errorf("%w: project %d must be positive", ErrInvalidPayload, e.Project)
	}
	return nil
}

func isDigits(s string) bool {
	_, err := strconv.ParseUint(s, 10, 64)
	return err == nil
}