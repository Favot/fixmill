package audit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Favot/fixmill/internal/sentryevent"
)

func mustPayload(t *testing.T) sentryevent.Payload {
	t.Helper()
	var p sentryevent.Payload
	if err := json.Unmarshal([]byte(sentryevent.FullPayloadJSON), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	return p
}

func TestBuildInput_AllowlistedOnly(t *testing.T) {
	t.Parallel()

	in := BuildInput(mustPayload(t))

	if in.Title != "TypeError: Cannot read properties of undefined (reading 'plan')" {
		t.Errorf("title not copied: %q", in.Title)
	}
	if in.Level != "error" || in.Platform != "javascript" {
		t.Errorf("level/platform missing: %q/%q", in.Level, in.Platform)
	}
	if in.Release != "web@1.4.2" {
		t.Errorf("release missing: %q", in.Release)
	}

	// exception type + value copied
	if in.ExceptionType != "TypeError" {
		t.Errorf("exception_type = %q", in.ExceptionType)
	}
	if !strings.Contains(in.ExceptionValue, "Cannot read properties") {
		t.Errorf("exception_value = %q", in.ExceptionValue)
	}

	// tags filtered: api_key, auth_token dropped; environment/browser/url kept
	if len(in.Tags) != 3 {
		t.Fatalf("tags count = %d, want 3 (env, browser, url): %v", len(in.Tags), in.Tags)
	}
	wantKeys := map[string]bool{"environment": true, "browser": true, "url": true}
	for _, kv := range in.Tags {
		if !wantKeys[kv[0]] {
			t.Errorf("tag %q should have been filtered out", kv[0])
		}
		if strings.Contains(strings.Join(kv, "|"), "SECRET_MUST_NOT_LEAK") {
			t.Errorf("tag value leaked secret: %v", kv)
		}
	}

	// url.Values.Encode() sorts keys alphabetically.
	if in.Request == nil {
		t.Fatal("request nil")
	}
	if in.Request.Method != "POST" {
		t.Errorf("request.method = %q", in.Request.Method)
	}
	if !strings.Contains(in.Request.URL, "plan=redacted") || !strings.Contains(in.Request.URL, "token=redacted") {
		t.Errorf("url query masking wrong: %q", in.Request.URL)
	}
	if strings.Contains(in.Request.URL, "SECRET_MUST_NOT_LEAK") {
		t.Errorf("url leaked secret: %q", in.Request.URL)
	}

	if in.Contexts.Browser.Name != "Chrome" || in.Contexts.Browser.Version != "128" {
		t.Errorf("browser context wrong: %+v", in.Contexts.Browser)
	}
	if in.Contexts.OS.Name != "macOS" {
		t.Errorf("os context wrong: %+v", in.Contexts.OS)
	}
	if in.Contexts.Device.Name != "Mac" {
		t.Errorf("device context wrong: %+v", in.Contexts.Device)
	}

	if in.SDK.Name != "sentry.javascript.browser" || in.SDK.Version != "8.0.0" {
		t.Errorf("sdk wrong: %+v", in.SDK)
	}

	if in.Frames == nil {
		t.Fatal("frames nil")
	}
	if len(in.Frames) != 3 {
		t.Fatalf("frames count = %d, want 3 (top in-app + first non-in-app)", len(in.Frames))
	}

	// Frames are leaf-first: error site is index 0.
	if !strings.Contains(in.Frames[0].ContextLine, "user.subscription.plan") {
		t.Errorf("top frame context_line wrong: %q", in.Frames[0].ContextLine)
	}
	if !strings.Contains(in.Frames[1].ContextLine, "return post") {
		t.Errorf("second frame context_line wrong: %q", in.Frames[1].ContextLine)
	}

	if len(in.Fingerprint) != 3 || in.Fingerprint[0] != "{{ default }}" {
		t.Errorf("fingerprint wrong: %v", in.Fingerprint)
	}
}

func TestBuildInput_MarshalableClean(t *testing.T) {
	t.Parallel()

	in := BuildInput(mustPayload(t))
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	s := string(b)
	for _, secret := range []string{"SECRET_MUST_NOT_LEAK", "[email protected]", "203.0.113.42", "sk_live_"} {
		if strings.Contains(s, secret) {
			t.Errorf("serialized AuditInput leaks %q: %s", secret, s)
		}
	}
}

func TestBuildInput_FrameSizeBudget(t *testing.T) {
	t.Parallel()

	p := mustPayload(t)
	frames := make([]sentryevent.Frame, 0, 30)
	for i := 0; i < 25; i++ {
		frames = append(frames, sentryevent.Frame{
			Filename:    "app/file.go",
			Lineno:      i + 1,
			InApp:       true,
			ContextLine: strings.Repeat("x", 400),
		})
	}
	for i := 0; i < 5; i++ {
		frames = append(frames, sentryevent.Frame{
			Filename:    "node:internal/lib.js",
			Lineno:      i + 1,
			InApp:       false,
			ContextLine: strings.Repeat("y", 400),
		})
	}
	// Sentry sends leaf-first: error site at index 0.
	p.Data.Event.Exception.Values[0].Stacktrace.Frames = frames

	in := BuildInput(p)

	if len(in.Frames) != 11 {
		t.Fatalf("frames count = %d, want 11 (top 10 in-app + first non-in-app)", len(in.Frames))
	}
	for i, f := range in.Frames {
		if len(f.ContextLine) > 201 { // 200 char cap + slack
			t.Errorf("frame[%d] context_line too long: %d", i, len(f.ContextLine))
		}
	}
	if in.Frames[len(in.Frames)-1].InApp {
		t.Errorf("last frame should be the first non-in-app frame")
	}
}

func TestTruncateRunes_NoMidCodepoint(t *testing.T) {
	t.Parallel()

	// "café" = 4 runes, but 5 bytes. A byte-truncation at 5 would split
	// nothing; at 4 would split the é. The rune-aware truncator must
	// keep all 4 runes when asked for 4+.
	got := truncateRunes("café", 4)
	if got != "café" {
		t.Errorf("truncateRunes(café, 4) = %q, want %q", got, "café")
	}
	if truncateRunes("café", 3) != "caf" {
		t.Errorf("truncateRunes(café, 3) = %q, want %q", truncateRunes("café", 3), "caf")
	}
}