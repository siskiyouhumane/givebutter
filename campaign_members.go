package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// CampaignMember is a fundraiser who joined a campaign.
type CampaignMember struct {
	ID          int64   `json:"id"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	DisplayName string  `json:"display_name"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	Picture     string  `json:"picture"`
	URL         string  `json:"url"`
	Raised      float64 `json:"raised"`
	Goal        float64 `json:"goal"`
	// Donors and Items are counts.
	Donors    int64     `json:"donors"`
	Items     int64     `json:"items"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`

	// Raw is the member as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a member as Givebutter writes one.
func (m *CampaignMember) UnmarshalJSON(data []byte) error { return decodeRecord(data, m) }

// CampaignMembersService is the fundraisers who joined one campaign. They
// can be read and removed. Get one from CampaignsService.Members.
type CampaignMembersService struct {
	client     *Client
	campaignID int64
}

// List reads one page of the campaign's members.
func (s *CampaignMembersService) List(ctx context.Context, options *ListOptions) (*Page[CampaignMember], error) {
	return list[CampaignMember](ctx, s.client, at("v1/campaigns/%s/members", s.campaignID), encodeQuery(options))
}

// All walks every member of the campaign, page after page.
func (s *CampaignMembersService) All(ctx context.Context, options *ListOptions) iter.Seq2[*CampaignMember, error] {
	return all[CampaignMember](ctx, s.client, at("v1/campaigns/%s/members", s.campaignID), encodeQuery(options))
}

// Find reads one member.
func (s *CampaignMembersService) Find(ctx context.Context, id int64) (*CampaignMember, error) {
	return find[CampaignMember](ctx, s.client, at("v1/campaigns/%s/members/%s", s.campaignID, id), nil)
}

// Delete removes a member from the campaign.
func (s *CampaignMembersService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, at("v1/campaigns/%s/members/%s", s.campaignID, id))
}
