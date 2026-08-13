package sentryevent

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestPayload_UnmarshalAndValidate(t *testing.T) {
	t.Parallel()

	var p Payload
	if err := json.Unmarshal([]byte(FullPayloadJSON), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	if got, want := p.Action, "triggered"; got != want {
		t.Errorf("action = %q, want %q", got, want)
	}
	if got, want := p.Data.Event.EventID, "9f2e1a3b4c5d6e7f8091a2b3c4d5e6f7"; got != want {
		t.Errorf("event_id = %q, want %q", got, want)
	}
	if got, want := p.Data.Event.IssueID, "4512345678"; got != want {
		t.Errorf("issue_id = %q, want %q", got, want)
	}
	if got, want := p.Data.Event.Project, 17; got != want {
		t.Errorf("project = %d, want %d", got, want)
	}
	if got, want := p.Data.Event.Level, "error"; got != want {
		t.Errorf("level = %q, want %q", got, want)
	}

	if got, want := len(p.Data.Event.Tags), 5; got != want {
		t.Fatalf("len(tags) = %d, want %d", got, want)
	}
	if got, want := p.Data.Event.Tags[0][0], "environment"; got != want {
		t.Errorf("tags[0][0] = %q, want %q", got, want)
	}

	frames := p.Data.Event.Exception.Values[0].Stacktrace.Frames
	if got, want := len(frames), 3; got != want {
		t.Fatalf("len(frames) = %d, want %d", got, want)
	}
	if got, want := len(frames[0].Vars["user"].(map[string]any)), 2; got != want {
		t.Errorf("vars shape: got %v want 2 keys", got)
	}
	if !frames[0].Data.OrigInApp {
		t.Errorf("data.orig_in_app not preserved")
	}

	if got, want := p.Data.Event.User.Email, "[email protected]"; got != want {
		t.Errorf("user.email = %q, want %q", got, want)
	}
	if got, want := p.Data.Event.Request.Method, "POST"; got != want {
		t.Errorf("request.method = %q, want %q", got, want)
	}
	if got, want := p.Data.Event.Contexts.Browser.Name, "Chrome"; got != want {
		t.Errorf("browser.name = %q, want %q", got, want)
	}
}

func TestPayload_Validate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		mutate  func(*Payload)
		wantErr string
	}{
		{
			name:    "empty event_id",
			mutate:  func(p *Payload) { p.Data.Event.EventID = "" },
			wantErr: "event_id",
		},
		{
			name:    "empty issue_id",
			mutate:  func(p *Payload) { p.Data.Event.IssueID = "" },
			wantErr: "issue_id",
		},
		{
			name:    "empty title",
			mutate:  func(p *Payload) { p.Data.Event.Title = "" },
			wantErr: "title",
		},
		{
			name:    "wrong action",
			mutate:  func(p *Payload) { p.Action = "resolved" },
			wantErr: "action",
		},
		{
			name:    "non-numeric issue_id",
			mutate:  func(p *Payload) { p.Data.Event.IssueID = "not-a-number" },
			wantErr: "issue_id",
		},
		{
			name:    "event_id wrong length",
			mutate:  func(p *Payload) { p.Data.Event.EventID = "short" },
			wantErr: "event_id",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var p Payload
			if err := json.Unmarshal([]byte(FullPayloadJSON), &p); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			tc.mutate(&p)
			err := p.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
			if !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("expected ErrInvalidPayload, got %v", err)
			}
		})
	}
}

func TestPayload_UnmarshalGarbage(t *testing.T) {
	t.Parallel()

	var p Payload
	if err := json.Unmarshal([]byte(`{"action": "triggered", "data": {"event": {}}}`), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := p.Validate(); err == nil {
		t.Fatalf("expected validation error for empty event")
	}
}