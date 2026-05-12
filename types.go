// Package ask4me provides a Go SDK for the Ask4Me API.
// Official server: https://github.com/easychen/ask4me
package ask4me

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// ---------------------------------------------------------------------------
// Request payload types
// ---------------------------------------------------------------------------

// Payload is a typed representation of the Ask4Me request body.
// All fields are optional except that at least one of MCD or JSONForms
// should be provided to make the request actionable.
type Payload struct {
	// Title is the notification title.
	Title string `json:"title,omitempty"`
	// Body is the notification body text.
	Body string `json:"body,omitempty"`
	// MCD is the interaction control description (buttons / input).
	// Ignored when JSONForms is set.
	MCD string `json:"mcd,omitempty"`
	// JSONForms renders a schema-driven form (POST only).
	// When set, MCD is ignored by the server.
	JSONForms *JSONFormsConfig `json:"jsonforms,omitempty"`
	// ExpiresInSeconds controls how long the request stays open.
	ExpiresInSeconds int `json:"expires_in_seconds,omitempty"`
	// RequestID is an optional pre-generated request ID.
	// Must start with "req_" and contain only lowercase letters, digits, and underscores.
	RequestID string `json:"request_id,omitempty"`
	// ServerChanActionLinks enables ServerChan 3 clickable Action Links
	// (requires ASK4ME_BASE_URL to be https).
	ServerChanActionLinks bool `json:"serverchan_action_links,omitempty"`
}

// Validate checks that a pre-generated RequestID follows the server's rules.
func (p *Payload) Validate() error {
	if p.RequestID != "" {
		ok, _ := regexp.MatchString(`^req_[a-z0-9_]+$`, p.RequestID)
		if !ok {
			return fmt.Errorf("ask4me: request_id must start with 'req_' and contain only lowercase letters, digits, and underscores")
		}
	}
	return nil
}

// JSONFormsConfig is the jsonforms sub-object accepted by the server.
type JSONFormsConfig struct {
	// Schema is the JSON Schema that describes the form fields.
	Schema json.RawMessage `json:"schema"`
	// UISchema is the optional JSON Forms UI schema for layout control.
	UISchema json.RawMessage `json:"uischema,omitempty"`
	// Data is the initial (pre-filled) form data.
	Data json.RawMessage `json:"data,omitempty"`
	// SubmitLabel is the text on the submit button (default: "Submit").
	SubmitLabel string `json:"submit_label,omitempty"`
}

// ---------------------------------------------------------------------------
// MCD builder helpers
// ---------------------------------------------------------------------------

// MCD is a fluent builder for the Interaction Control Description string.
//
//	mcd := ask4me.NewMCD().
//	    Buttons(ask4me.Button{Label: "OK", Value: "ok"}, ask4me.Button{Label: "Later", Value: "later"}).
//	    Input("note", "留言", "提交").
//	    Build()
type MCD struct {
	parts []string
}

// Button represents one button in a :::buttons block.
type Button struct {
	Label string
	Value string
}

// NewMCD creates a new MCD builder.
func NewMCD() *MCD { return &MCD{} }

// Buttons appends a :::buttons block to the MCD.
func (m *MCD) Buttons(buttons ...Button) *MCD {
	block := ":::buttons\n"
	for _, b := range buttons {
		block += fmt.Sprintf("- [%s](%s)\n", b.Label, b.Value)
	}
	block += ":::"
	m.parts = append(m.parts, block)
	return m
}

// Input appends an :::input block to the MCD.
// name is the field name (reserved for future use), label is the hint text,
// submit is the submit button label.
func (m *MCD) Input(name, label, submit string) *MCD {
	block := fmt.Sprintf(":::input name=%q label=%q submit=%q\n:::", name, label, submit)
	m.parts = append(m.parts, block)
	return m
}

// Build returns the final MCD string.
func (m *MCD) Build() string {
	out := ""
	for i, p := range m.parts {
		if i > 0 {
			out += "\n\n"
		}
		out += p
	}
	return out
}

// ---------------------------------------------------------------------------
// Response / event types
// ---------------------------------------------------------------------------

// SubmitData is the structured content of the data field in terminal events.
type SubmitData struct {
	// Action is the button value clicked by the user (empty when input was used).
	Action string `json:"action"`
	// Text is the text typed by the user (empty when a button was clicked).
	Text string `json:"text"`
	// Payload contains form data when jsonforms was used.
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Event represents a single server-sent event from the Ask4Me API.
type Event struct {
	// Type is the event type, e.g. "request.created", "user.submitted",
	// "request.expired", "notify.failed".
	Type string `json:"type,omitempty"`
	// ID is the unique event ID.
	ID string `json:"id,omitempty"`
	// RequestID is the server-assigned request ID (present on early events).
	RequestID string `json:"request_id,omitempty"`
	// InteractionURL is set on "request.created" events (SSE mode only).
	InteractionURL string `json:"interaction_url,omitempty"`
	// Data contains the submission payload on terminal events.
	Data *SubmitData `json:"data,omitempty"`
	// Raw holds the full original JSON bytes of this event.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON implements custom unmarshalling so Raw is always populated.
func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	if err := json.Unmarshal(data, (*Alias)(e)); err != nil {
		return err
	}
	e.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// IsTerminal reports whether this event ends the request lifecycle.
func (e *Event) IsTerminal() bool {
	return e.Type == "user.submitted" || e.Type == "request.expired" || e.Type == "notify.failed"
}

// NonStreamResponse is the JSON body returned by the server in nonStream mode.
type NonStreamResponse struct {
	RequestID     string      `json:"request_id"`
	LastEventType string      `json:"last_event_type"`
	Data          *SubmitData `json:"data,omitempty"`
	LastEventID   string      `json:"last_event_id"`
}

// ToEvent converts a NonStreamResponse into an Event so callers can use a
// uniform type regardless of which mode was used.
func (r *NonStreamResponse) ToEvent() *Event {
	ev := &Event{
		Type:      r.LastEventType,
		ID:        r.LastEventID,
		RequestID: r.RequestID,
		Data:      r.Data,
	}
	raw, _ := json.Marshal(r)
	ev.Raw = raw
	return ev
}
