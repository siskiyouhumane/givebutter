package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// Ticket is a ticket sold to an event. The kind of ticket it is one of is
// a CampaignTicket.
type Ticket struct {
	ID            string  `json:"id"`
	IDSuffix      string  `json:"id_suffix"`
	TransactionID string  `json:"transaction_id"`
	Name          string  `json:"name"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	Email         string  `json:"email"`
	Phone         string  `json:"phone"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	RetailPrice   float64 `json:"retail_price"`
	// PDF is the address of the ticket as a PDF.
	PDF          string        `json:"pdf"`
	CustomFields []CustomField `json:"custom_fields"`
	// CheckedInAt is zero until the ticket is used at the door.
	CheckedInAt time.Time `json:"checked_in_at,omitzero"`
	CreatedAt   time.Time `json:"created_at,omitzero"`
	UpdatedAt   time.Time `json:"updated_at,omitzero"`

	// Raw is the ticket as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a ticket as Givebutter writes one.
func (t *Ticket) UnmarshalJSON(data []byte) error { return decodeRecord(data, t) }

// IsCheckedIn reports whether the ticket has been used at the door.
func (t *Ticket) IsCheckedIn() bool { return !t.CheckedInAt.IsZero() }

// TicketsService is the endpoints for tickets sold, which only read.
type TicketsService service

// List reads one page of tickets.
func (s *TicketsService) List(ctx context.Context, options *ListOptions) (*Page[Ticket], error) {
	return list[Ticket](ctx, s.client, at("v1/tickets"), encodeQuery(options))
}

// All walks every ticket, page after page.
func (s *TicketsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Ticket, error] {
	return all[Ticket](ctx, s.client, at("v1/tickets"), encodeQuery(options))
}

// Find reads one ticket.
func (s *TicketsService) Find(ctx context.Context, id string) (*Ticket, error) {
	return find[Ticket](ctx, s.client, at("v1/tickets/%s", id), nil)
}
