package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// Message is an email or a text sent from Givebutter Engage.
type Message struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
	// Channel is how it was sent.
	Channel      string `json:"channel"`
	InternalName string `json:"internal_name"`
	Subject      string `json:"subject"`
	Preheader    string `json:"preheader"`
	Body         string `json:"body"`
	// RecipientFilters is who the message was for, kept as Givebutter
	// sent it.
	RecipientFilters json.RawMessage `json:"recipient_filters"`
	RecipientCount   int64           `json:"recipient_count"`
	SentAt           time.Time       `json:"sent_at,omitzero"`
	SendingAt        time.Time       `json:"sending_at,omitzero"`
	CreatedAt        time.Time       `json:"created_at,omitzero"`
	UpdatedAt        time.Time       `json:"updated_at,omitzero"`

	// Raw is the message as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a message as Givebutter writes one.
func (m *Message) UnmarshalJSON(data []byte) error { return decodeRecord(data, m) }

// MessagesService is the messages endpoints, which only read.
type MessagesService service

// List reads one page of messages.
func (s *MessagesService) List(ctx context.Context, options *ListOptions) (*Page[Message], error) {
	return list[Message](ctx, s.client, at("v1/messages"), encodeQuery(options))
}

// All walks every message, page after page.
func (s *MessagesService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Message, error] {
	return all[Message](ctx, s.client, at("v1/messages"), encodeQuery(options))
}

// Find reads one message.
func (s *MessagesService) Find(ctx context.Context, id int64) (*Message, error) {
	return find[Message](ctx, s.client, at("v1/messages/%s", id), nil)
}
