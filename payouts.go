package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// Payout is money paid out to the account's bank.
type Payout struct {
	ID         string  `json:"id"`
	CampaignID int64   `json:"campaign_id"`
	Method     string  `json:"method"`
	Status     string  `json:"status"`
	Amount     float64 `json:"amount"`
	Fee        float64 `json:"fee"`
	Tip        float64 `json:"tip"`
	Payout     float64 `json:"payout"`
	Currency   string  `json:"currency"`
	Memo       string  `json:"memo"`
	// Address is kept as Givebutter sent it.
	Address    json.RawMessage `json:"address"`
	ExpectedAt time.Time       `json:"expected_at,omitzero"`
	PaidAt     time.Time       `json:"paid_at,omitzero"`
	CreatedAt  time.Time       `json:"created_at,omitzero"`
	UpdatedAt  time.Time       `json:"updated_at,omitzero"`

	// Raw is the payout as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a payout as Givebutter writes one.
func (p *Payout) UnmarshalJSON(data []byte) error { return decodeRecord(data, p) }

// PayoutsService is the payouts endpoints, which only read.
type PayoutsService service

// List reads one page of payouts.
func (s *PayoutsService) List(ctx context.Context, options *ListOptions) (*Page[Payout], error) {
	return list[Payout](ctx, s.client, at("v1/payouts"), encodeQuery(options))
}

// All walks every payout, page after page.
func (s *PayoutsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Payout, error] {
	return all[Payout](ctx, s.client, at("v1/payouts"), encodeQuery(options))
}

// Find reads one payout.
func (s *PayoutsService) Find(ctx context.Context, id string) (*Payout, error) {
	return find[Payout](ctx, s.client, at("v1/payouts/%s", id), nil)
}
