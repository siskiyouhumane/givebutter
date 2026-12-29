package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// Pledge is a promised gift, and how far it has been fulfilled.
type Pledge struct {
	ID              int64   `json:"id"`
	ContactID       int64   `json:"contact_id"`
	CampaignID      int64   `json:"campaign_id"`
	FundID          string  `json:"fund_id"`
	Type            string  `json:"type"`
	Status          string  `json:"status"`
	StatusFriendly  string  `json:"status_friendly"`
	Amount          float64 `json:"amount"`
	AmountFulfilled float64 `json:"amount_fulfilled"`
	AmountRemaining float64 `json:"amount_remaining"`
	Memo            string  `json:"memo"`

	// The installment and fulfillment dates are dates as Givebutter
	// writes them.
	InstallmentFrequency    string `json:"installment_frequency"`
	FirstInstallmentDate    string `json:"first_installment_date"`
	NextInstallmentDate     string `json:"next_installment_date"`
	ExpectedFulfillmentDate string `json:"expected_fulfillment_date"`

	FeeCoverageType       string `json:"fee_coverage_type"`
	FeeCoverageVisibility string `json:"fee_coverage_visibility"`

	AllowCustomAmount     bool `json:"allow_custom_amount"`
	AutoRemind            bool `json:"auto_remind"`
	IncludeInCampaignGoal bool `json:"include_in_campaign_goal"`
	TipsEnabled           bool `json:"tips_enabled"`

	LastRemindedAt time.Time `json:"last_reminded_at,omitzero"`
	CanceledAt     time.Time `json:"canceled_at,omitzero"`
	PledgedAt      time.Time `json:"pledged_at,omitzero"`
	CreatedAt      time.Time `json:"created_at,omitzero"`
	UpdatedAt      time.Time `json:"updated_at,omitzero"`

	// Raw is the pledge as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a pledge as Givebutter writes one.
func (p *Pledge) UnmarshalJSON(data []byte) error { return decodeRecord(data, p) }

// PledgesService is the pledges endpoints, which only read.
type PledgesService service

// List reads one page of pledges.
func (s *PledgesService) List(ctx context.Context, options *ListOptions) (*Page[Pledge], error) {
	return list[Pledge](ctx, s.client, at("v1/pledges"), encodeQuery(options))
}

// All walks every pledge, page after page.
func (s *PledgesService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Pledge, error] {
	return all[Pledge](ctx, s.client, at("v1/pledges"), encodeQuery(options))
}

// Find reads one pledge.
func (s *PledgesService) Find(ctx context.Context, id int64) (*Pledge, error) {
	return find[Pledge](ctx, s.client, at("v1/pledges/%s", id), nil)
}
