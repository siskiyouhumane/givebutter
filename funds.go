package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"time"
)

// Fund is a fund gifts can be designated to.
type Fund struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	// Supporters is a count.
	Raised     float64   `json:"raised"`
	Supporters int64     `json:"supporters"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	UpdatedAt  time.Time `json:"updated_at,omitzero"`

	// Raw is the fund as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a fund as Givebutter writes one.
func (f *Fund) UnmarshalJSON(data []byte) error { return decodeRecord(data, f) }

// FundParams is a fund to create, or what to change on one. A field left
// zero is not sent.
type FundParams struct {
	// Name is required, on an update too.
	Name string `json:"name"`
	Code string `json:"code"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// FundsService is the funds endpoints.
type FundsService service

// List reads one page of funds.
func (s *FundsService) List(ctx context.Context, options *ListOptions) (*Page[Fund], error) {
	return list[Fund](ctx, s.client, at("v1/funds"), encodeQuery(options))
}

// All walks every fund, page after page.
func (s *FundsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Fund, error] {
	return all[Fund](ctx, s.client, at("v1/funds"), encodeQuery(options))
}

// Find reads one fund.
func (s *FundsService) Find(ctx context.Context, id string) (*Fund, error) {
	return find[Fund](ctx, s.client, at("v1/funds/%s", id), nil)
}

// Create makes a fund.
func (s *FundsService) Create(ctx context.Context, params FundParams) (*Fund, error) {
	return write[Fund](ctx, s.client, http.MethodPost, at("v1/funds"), params, params.Extra)
}

// Update changes a fund.
func (s *FundsService) Update(ctx context.Context, id string, params FundParams) (*Fund, error) {
	return write[Fund](ctx, s.client, http.MethodPut, at("v1/funds/%s", id), params, params.Extra)
}

// Delete removes a fund.
func (s *FundsService) Delete(ctx context.Context, id string) error {
	return remove(ctx, s.client, at("v1/funds/%s", id))
}
