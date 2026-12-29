package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"time"
)

// The kinds of discount: a share of the price, or a fixed amount off it.
const (
	DiscountTypePercentage = "percentage"
	DiscountTypeFixed      = "fixed"
)

// DiscountCodeTypes lists every kind of discount.
var DiscountCodeTypes = []string{DiscountTypePercentage, DiscountTypeFixed}

// DiscountCode is a discount code on a campaign's items.
type DiscountCode struct {
	ID         int64  `json:"id"`
	CampaignID int64  `json:"campaign_id"`
	Code       string `json:"code"`
	// Type is DiscountTypePercentage or DiscountTypeFixed, and Amount the percent
	// or the sum taken off.
	Type   string  `json:"type"`
	Amount float64 `json:"amount"`
	// Uses is how many times the code may be used, and Used how many
	// times it has been.
	Uses          int64   `json:"uses"`
	Used          int64   `json:"used"`
	TotalDiscount float64 `json:"total_discount"`
	Active        bool    `json:"active"`
	AllItems      bool    `json:"all_items"`
	IncludeFuture bool    `json:"include_future"`
	// Items and AppliesTo say which items the code is good for, kept as
	// Givebutter sent them.
	Items     json.RawMessage `json:"items"`
	AppliesTo json.RawMessage `json:"applies_to"`
	StartsAt  time.Time       `json:"starts_at,omitzero"`
	ExpiresAt time.Time       `json:"expires_at,omitzero"`
	CreatedAt time.Time       `json:"created_at,omitzero"`
	UpdatedAt time.Time       `json:"updated_at,omitzero"`

	// Raw is the discount code as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a discount code as Givebutter writes one.
func (d *DiscountCode) UnmarshalJSON(data []byte) error { return decodeRecord(data, d) }

// DiscountCodeParams is a discount code to create, or what to change on
// one. A field left zero is not sent.
type DiscountCodeParams struct {
	// Code, Type, Amount and Active are required when creating, and
	// Amount on every update.
	Code   string  `json:"code"`
	Type   string  `json:"type"`
	Amount float64 `json:"amount"`
	Active *bool   `json:"active"`
	// Uses is how many times the code may be used.
	Uses          int64     `json:"uses"`
	IncludeFuture *bool     `json:"include_future"`
	StartsAt      time.Time `json:"starts_at"`
	ExpiresAt     time.Time `json:"expires_at"`

	// Extra is sent as well, which is where the items a code is good for
	// go: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// DiscountCodesService is one campaign's discount codes. Get one from
// CampaignsService.DiscountCodes.
type DiscountCodesService struct {
	client     *Client
	campaignID int64
}

// List reads one page of the campaign's discount codes.
func (s *DiscountCodesService) List(ctx context.Context, options *ListOptions) (*Page[DiscountCode], error) {
	return list[DiscountCode](ctx, s.client, at("v1/campaigns/%s/discount-codes", s.campaignID), encodeQuery(options))
}

// All walks every discount code of the campaign, page after page.
func (s *DiscountCodesService) All(ctx context.Context, options *ListOptions) iter.Seq2[*DiscountCode, error] {
	return all[DiscountCode](ctx, s.client, at("v1/campaigns/%s/discount-codes", s.campaignID), encodeQuery(options))
}

// Find reads one discount code.
func (s *DiscountCodesService) Find(ctx context.Context, id int64) (*DiscountCode, error) {
	return find[DiscountCode](ctx, s.client, s.at(id), nil)
}

// Create adds a discount code to the campaign.
func (s *DiscountCodesService) Create(ctx context.Context, params DiscountCodeParams) (*DiscountCode, error) {
	return write[DiscountCode](ctx, s.client, http.MethodPost, at("v1/campaigns/%s/discount-codes", s.campaignID), params, params.Extra)
}

// Update changes a discount code.
func (s *DiscountCodesService) Update(ctx context.Context, id int64, params DiscountCodeParams) (*DiscountCode, error) {
	return write[DiscountCode](ctx, s.client, http.MethodPut, s.at(id), params, params.Extra)
}

// Delete removes a discount code. One that has been used can't be removed,
// and the error is then a ValidationError; make it inactive instead.
func (s *DiscountCodesService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, s.at(id))
}

func (s *DiscountCodesService) at(id int64) target {
	return at("v1/campaigns/%s/discount-codes/%s", s.campaignID, id)
}
