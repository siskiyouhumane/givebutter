package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"time"
)

// CampaignTeam is a team within a campaign.
type CampaignTeam struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Logo   string  `json:"logo"`
	Slug   string  `json:"slug"`
	URL    string  `json:"url"`
	Raised float64 `json:"raised"`
	Goal   float64 `json:"goal"`
	// Supporters and Members are counts.
	Supporters int64     `json:"supporters"`
	Members    int64     `json:"members"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	UpdatedAt  time.Time `json:"updated_at,omitzero"`

	// Raw is the team as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a team as Givebutter writes one.
func (t *CampaignTeam) UnmarshalJSON(data []byte) error { return decodeRecord(data, t) }

// CampaignTeamsService is the teams within one campaign. They can be read
// and removed. Get one from CampaignsService.Teams.
type CampaignTeamsService struct {
	client     *Client
	campaignID int64
}

// List reads one page of the campaign's teams.
func (s *CampaignTeamsService) List(ctx context.Context, options *ListOptions) (*Page[CampaignTeam], error) {
	return list[CampaignTeam](ctx, s.client, at("v1/campaigns/%s/teams", s.campaignID), encodeQuery(options))
}

// All walks every team of the campaign, page after page.
func (s *CampaignTeamsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*CampaignTeam, error] {
	return all[CampaignTeam](ctx, s.client, at("v1/campaigns/%s/teams", s.campaignID), encodeQuery(options))
}

// Find reads one team.
func (s *CampaignTeamsService) Find(ctx context.Context, id int64) (*CampaignTeam, error) {
	return find[CampaignTeam](ctx, s.client, at("v1/campaigns/%s/teams/%s", s.campaignID, id), nil)
}

// Delete removes a team from the campaign.
func (s *CampaignTeamsService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, at("v1/campaigns/%s/teams/%s", s.campaignID, id))
}
