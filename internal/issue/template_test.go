package issue

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Favot/fixmill/internal/audit"
	"github.com/Favot/fixmill/internal/sentryevent"
)

const issueID = "4512345678"

func fullInput(t *testing.T) audit.Input {
	t.Helper()
	const fixture = `{
  "action": "triggered",
  "data": {
    "event": {
      "event_id": "9f2e1a3b4c5d6e7f8091a2b3c4d5e6f7",
      "issue_id": "4512345678",
      "project": 17,
      "title": "TypeError: Cannot read properties of undefined (reading 'plan')",
      "level": "error",
      "platform": "javascript",
      "culprit": "CheckoutForm(billing/checkout)",
      "datetime": "2026-08-13T09:41:22Z",
      "type": "error",
      "release": "web@1.4.2",
      "tags": [["environment", "production"], ["browser", "Chrome 128"]],
      "exception": {"values": [{"type": "TypeError", "value": "x", "stacktrace": {"frames": [{"filename": "billing/checkout.tsx", "function": "handleSubmit", "lineno": 142, "in_app": true, "context_line": "const plan = user.subscription.plan"}]}}]}
    }
  }
}`
	var p sentryevent.Payload
	if err := json.Unmarshal([]byte(fixture), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	return audit.BuildInput(p)
}

func TestTemplate_TitleAndDedupMarker(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	tpl := Template{
		Input:    in,
		IssueID:  issueID,
		Verdict:  audit.VerdictFixable,
		Audit:    AuditResult{RootCause: "x", AffectedFiles: []string{"a"}, ReproHypothesis: "y"},
		EventURL: "https://sentry.io/organizations/acme/issues/4512345678/events/9f2e1a3b/",
	}
	got := tpl.Render()

	if !strings.HasPrefix(got.Title, "[Sentry] ") {
		t.Errorf("title missing prefix: %q", got.Title)
	}
	if !strings.Contains(got.Title, "TypeError") {
		t.Errorf("title missing event title: %q", got.Title)
	}
	if len(got.Title) > 120 {
		t.Errorf("title too long: %d chars", len(got.Title))
	}
	wantMarker := `<!-- fixmill:sentry-issue-id=4512345678 -->`
	if !strings.Contains(got.Body, wantMarker) {
		t.Errorf("body missing dedup marker %q", wantMarker)
	}
	wantLabels := []string{"sentry", "auto:fixable"}
	for _, l := range wantLabels {
		found := false
		for _, gl := range got.Labels {
			if gl == l {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("label %q missing: %v", l, got.Labels)
		}
	}
}

func TestTemplate_TitleTruncation(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("a", 300)
	in := fullInput(t)
	in.Title = long
	got := Template{Input: in, IssueID: issueID, Verdict: audit.VerdictFixable, Audit: AuditResult{}}.Render()
	if utf8.RuneCountInString(got.Title) > 120 {
		t.Errorf("title not truncated: %d chars", utf8.RuneCountInString(got.Title))
	}
	if !strings.HasPrefix(got.Title, "[Sentry] ") {
		t.Errorf("title prefix missing after truncation: %q", got.Title)
	}
}

func TestTemplate_TitleStripsControlChars(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	in.Title = "boom\x00\x01\x07bad"
	got := Template{Input: in, IssueID: issueID, Verdict: audit.VerdictNeedsHuman, Audit: AuditResult{}}.Render()
	if strings.ContainsAny(got.Title, "\x00\x01\x07") {
		t.Errorf("control chars survived: %q", got.Title)
	}
}

func TestTemplate_TitleTruncationRuneAware(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	// "café" repeated — 4 runes per "café" but 5 bytes (é = 2 bytes).
	// 60 copies = 240 runes / 300 bytes. Rune-aware truncator must stop
	// at 120 runes without splitting the é.
	in.Title = strings.Repeat("café", 60)
	got := Template{Input: in, IssueID: issueID, Verdict: audit.VerdictFixable, Audit: AuditResult{}}.Render()
	if utf8.RuneCountInString(got.Title) > 120 {
		t.Errorf("title too long: %d runes", utf8.RuneCountInString(got.Title))
	}
	for i, r := range got.Title {
		if r == 0xFFFD { // replacement rune from split codepoint
			t.Errorf("title has split codepoint at byte %d: %q", i, got.Title)
		}
	}
}

func TestTemplate_BodyHasRobotEmoji(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	got := Template{Input: in, IssueID: issueID, Verdict: audit.VerdictFixable, Audit: AuditResult{}}.Render()
	if !strings.Contains(got.Body, "🤖") {
		t.Errorf("body missing audit disclaimer emoji")
	}
}

func TestTemplate_LabelsByVerdict(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	cases := []struct {
		v    audit.Verdict
		want string
	}{
		{audit.VerdictFixable, "auto:fixable"},
		{audit.VerdictNeedsHuman, "auto:needs-human"},
		{audit.VerdictIgnored, "auto:ignored"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			tpl := Template{Input: in, IssueID: issueID, Verdict: tc.v, Audit: AuditResult{}}
			got := tpl.Render()
			found := false
			for _, l := range got.Labels {
				if l == tc.want {
					found = true
				}
			}
			if !found {
				t.Errorf("expected label %q in %v", tc.want, got.Labels)
			}
			if !strings.Contains(got.Body, tc.want) {
				t.Errorf("body missing verdict label %q", tc.want)
			}
		})
	}
}

func TestTemplate_BodyContainsAuditAndSentryContext(t *testing.T) {
	t.Parallel()

	in := fullInput(t)
	got := Template{
		Input:    in,
		IssueID:  issueID,
		Verdict:  audit.VerdictFixable,
		Audit:    AuditResult{RootCause: "subscription was undefined", AffectedFiles: []string{"billing/checkout.tsx"}, ReproHypothesis: "submit without subscription"},
		EventURL: "https://sentry.io/o/x/issues/4512345678/events/9f2e1a/",
	}.Render()

	for _, want := range []string{
		"## Audit",
		"## Sentry context",
		"## Stacktrace",
		"<details>",
		"sentry",
		"subscription was undefined",
		"billing/checkout.tsx",
		"submit without subscription",
		"Chrome 128",
	} {
		if !strings.Contains(got.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}