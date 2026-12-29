package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
)

// CampaignTicket is a kind of ticket an event campaign sells. A ticket
// that was sold is a Ticket.
type CampaignTicket struct {
	ID            int64   `json:"id"`
	CampaignID    int64   `json:"campaign_id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	RetailPrice   float64 `json:"retail_price"`
	TotalQuantity int64   `json:"total_quantity"`
	// Subtype is "physical", "digital" or "hybrid", and Scope "registrant"
	// or "event".
	Subtype       string `json:"subtype"`
	Scope         string `json:"scope"`
	Active        bool   `json:"active"`
	BundleOnly    bool   `json:"bundle_only"`
	HideRemaining bool   `json:"hide_remaining"`
	// Bundles, CustomFields and Pictures are kept as Givebutter sent them.
	Bundles      json.RawMessage `json:"bundles"`
	CustomFields json.RawMessage `json:"custom_fields"`
	Pictures     json.RawMessage `json:"pictures"`

	// Raw is the ticket type as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a ticket type as Givebutter writes one.
func (t *CampaignTicket) UnmarshalJSON(data []byte) error { return decodeRecord(data, t) }

// CampaignTicketParams is a kind of ticket to create. A field left zero is
// not sent.
type CampaignTicketParams struct {
	// Name and Price are required. Price is a pointer so that a free
	// ticket can say 0.
	Name          string   `json:"name"`
	Price         *float64 `json:"price"`
	RetailPrice   float64  `json:"retail_price"`
	Description   string   `json:"description"`
	TotalQuantity int64    `json:"total_quantity"`
	// Subtype is "physical", "digital" or "hybrid", and Scope "registrant"
	// or "event".
	Subtype       string `json:"subtype"`
	Scope         string `json:"scope"`
	Active        *bool  `json:"active"`
	BundleOnly    *bool  `json:"bundle_only"`
	HideRemaining *bool  `json:"hide_remaining"`

	// Extra is sent as well, which is where bundles, custom fields and
	// pictures go: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// CampaignTicketsService is the kinds of ticket one event campaign sells.
// They can be read and created. Get one from CampaignsService.Tickets.
type CampaignTicketsService struct {
	client     *Client
	campaignID int64
}

// List reads one page of the campaign's ticket types.
func (s *CampaignTicketsService) List(ctx context.Context, options *ListOptions) (*Page[CampaignTicket], error) {
	return list[CampaignTicket](ctx, s.client, at("v1/campaigns/%s/items/tickets", s.campaignID), encodeQuery(options))
}

// All walks every ticket type of the campaign, page after page.
func (s *CampaignTicketsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*CampaignTicket, error] {
	return all[CampaignTicket](ctx, s.client, at("v1/campaigns/%s/items/tickets", s.campaignID), encodeQuery(options))
}

// Find reads one ticket type.
func (s *CampaignTicketsService) Find(ctx context.Context, id int64) (*CampaignTicket, error) {
	return find[CampaignTicket](ctx, s.client, at("v1/campaigns/%s/items/tickets/%s", s.campaignID, id), nil)
}

// Create adds a kind of ticket to the campaign.
func (s *CampaignTicketsService) Create(ctx context.Context, params CampaignTicketParams) (*CampaignTicket, error) {
	return write[CampaignTicket](ctx, s.client, http.MethodPost, at("v1/campaigns/%s/items/tickets", s.campaignID), params, params.Extra)
}
