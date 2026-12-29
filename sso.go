package givebutter

import (
	"context"
	"encoding/json"
	"time"
)

// Account is the Givebutter account an API key belongs to.
type Account struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	URL         string `json:"url"`
	Tagline     string `json:"tagline"`
	Description string `json:"description"`
	// Logo and Cover are the addresses of the account's pictures.
	Logo  string `json:"logo"`
	Cover string `json:"cover"`
	Phone string `json:"phone"`
	Email string `json:"email"`

	Website   string `json:"website"`
	Facebook  string `json:"facebook"`
	Linkedin  string `json:"linkedin"`
	Twitter   string `json:"twitter"`
	Snapchat  string `json:"snapchat"`
	Instagram string `json:"instagram"`
	Tiktok    string `json:"tiktok"`
	Youtube   string `json:"youtube"`

	LastCampaignID int64     `json:"last_campaign_id"`
	CreatedAt      time.Time `json:"created_at,omitzero"`
	UpdatedAt      time.Time `json:"updated_at,omitzero"`

	// Raw is the account as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads an account as Givebutter writes one.
func (a *Account) UnmarshalJSON(data []byte) error { return decodeRecord(data, a) }

// SSOService is the single sign-on endpoints, which answer with the
// account a credential belongs to. They live under sso/v1 and not v1, and
// answer an ordinary API key with a 401: they are for the token of a
// single sign-on.
type SSOService service

// Account reads the account the credential belongs to.
func (s *SSOService) Account(ctx context.Context) (*Account, error) {
	return find[Account](ctx, s.client, at("sso/v1/account"), nil)
}

// Campaign reads one of the account's campaigns.
func (s *SSOService) Campaign(ctx context.Context, id int64) (*Campaign, error) {
	return find[Campaign](ctx, s.client, at("sso/v1/campaigns/%s", id), nil)
}
