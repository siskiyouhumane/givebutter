package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/url"
	"time"
)

// Plan is a recurring giving plan.
type Plan struct {
	ID        string `json:"id"`
	ContactID int64  `json:"contact_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	// Frequency is how often the plan bills.
	Frequency string  `json:"frequency"`
	Status    string  `json:"status"`
	Method    string  `json:"method"`
	Amount    float64 `json:"amount"`
	// FeeCovered is the fee the donor covers with each payment, an amount
	// and not a flag.
	FeeCovered float64 `json:"fee_covered"`
	// Givebutter writes a plan's times without a zone. They are read as
	// UTC.
	NextBillDate time.Time `json:"next_bill_date,omitzero"`
	StartAt      time.Time `json:"start_at,omitzero"`
	CanceledAt   time.Time `json:"canceled_at,omitzero"`
	CreatedAt    time.Time `json:"created_at,omitzero"`
	UpdatedAt    time.Time `json:"updated_at,omitzero"`

	// Raw is the plan as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a plan as Givebutter writes one.
func (p *Plan) UnmarshalJSON(data []byte) error { return decodeRecord(data, p) }

// PlanListOptions narrows a list of plans.
type PlanListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`
	// Contacts narrows the list to these contacts' plans.
	Contacts []int64 `url:"contacts"`
	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// PlanFindOptions is the donor's details, which the API lets ride along
// with a plan's id.
type PlanFindOptions struct {
	FirstName string `url:"first_name"`
	LastName  string `url:"last_name"`
	Email     string `url:"email"`
	Amount    string `url:"amount"`
}

// PlansService is the recurring plans endpoints, which only read.
type PlansService service

// List reads one page of plans.
func (s *PlansService) List(ctx context.Context, options *PlanListOptions) (*Page[Plan], error) {
	return list[Plan](ctx, s.client, at("v1/plans"), encodeQuery(options))
}

// All walks every plan the options match, page after page.
func (s *PlansService) All(ctx context.Context, options *PlanListOptions) iter.Seq2[*Plan, error] {
	return all[Plan](ctx, s.client, at("v1/plans"), encodeQuery(options))
}

// Find reads one plan.
func (s *PlansService) Find(ctx context.Context, id string) (*Plan, error) {
	return s.FindWith(ctx, id, nil)
}

// FindWith reads one plan, sending the donor's details with its id.
func (s *PlansService) FindWith(ctx context.Context, id string, options *PlanFindOptions) (*Plan, error) {
	return find[Plan](ctx, s.client, at("v1/plans/%s", id), encodeQuery(options))
}
