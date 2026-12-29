package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// The kinds of campaign.
const (
	CampaignTypeGeneral   = "general"
	CampaignTypeCollect   = "collect"
	CampaignTypeFundraise = "fundraise"
	CampaignTypeEvent     = "event"
)

// CampaignTypes lists every kind of campaign.
var CampaignTypes = []string{CampaignTypeGeneral, CampaignTypeCollect, CampaignTypeFundraise, CampaignTypeEvent}

// Campaign is a fundraising campaign.
type Campaign struct {
	ID int64 `json:"id"`
	// Code is the short code transactions name their campaign by.
	Code      string `json:"code"`
	AccountID string `json:"account_id"`
	EventID   int64  `json:"event_id"`
	// Type is one of CampaignTypes.
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	Subtitle    string  `json:"subtitle"`
	Description string  `json:"description"`
	Slug        string  `json:"slug"`
	URL         string  `json:"url"`
	Goal        float64 `json:"goal"`
	Raised      float64 `json:"raised"`
	Donors      int64   `json:"donors"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	// Public says whether the campaign is listed. An unlisted one is still
	// reachable by its URL; Status says whether it is live.
	Public   bool           `json:"public"`
	Timezone string         `json:"timezone"`
	Cover    *CampaignCover `json:"cover"`
	// Event is set on a campaign for an event.
	Event     *CampaignEvent    `json:"event"`
	Settings  []CampaignSetting `json:"settings"`
	EndAt     time.Time         `json:"end_at,omitzero"`
	CreatedAt time.Time         `json:"created_at,omitzero"`
	UpdatedAt time.Time         `json:"updated_at,omitzero"`

	// Raw is the campaign as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a campaign as Givebutter writes one.
func (c *Campaign) UnmarshalJSON(data []byte) error { return decodeRecord(data, c) }

// Setting is the value of the campaign's setting with this name, and
// whether it has one.
func (c *Campaign) Setting(name string) (any, bool) {
	for _, setting := range c.Settings {
		if setting.Name == name {
			return setting.Value, true
		}
	}
	return nil, false
}

// CampaignCover is the picture or video at the top of a campaign's page.
type CampaignCover struct {
	// Source is where it is kept ("upload", "youtube", "vimeo") and Type
	// whether it is an "image" or a "video".
	Source string `json:"source"`
	Type   string `json:"type"`
	URL    string `json:"url"`
}

// CampaignSetting is one of a campaign's settings, by name.
type CampaignSetting struct {
	Name string `json:"name"`
	// Value is true or false, text, a number, a list or an object,
	// depending on the setting.
	Value any `json:"value"`
}

// CampaignEvent is the event an event campaign is for.
type CampaignEvent struct {
	Title            string `json:"title"`
	Type             string `json:"type"`
	LocationName     string `json:"location_name"`
	AddressFormatted string `json:"address_formatted"`
	GooglePlaceID    string `json:"google_place_id"`
	Timezone         string `json:"timezone"`
	Details          string `json:"details"`
	Private          bool   `json:"private"`
	TicketsRequired  bool   `json:"tickets_required"`
	// Livestream is kept as text, whatever Givebutter sends for it.
	Livestream string `json:"livestream"`

	// Givebutter writes an event's times without a zone. They are read as
	// UTC, which is what they are in: Timezone is the zone the event is
	// shown in.
	StartAt           time.Time `json:"start_at,omitzero"`
	EndAt             time.Time `json:"end_at,omitzero"`
	LivestreamStartAt time.Time `json:"livestream_start_at,omitzero"`
	LivestreamEndAt   time.Time `json:"livestream_end_at,omitzero"`
	CreatedAt         time.Time `json:"created_at,omitzero"`
	UpdatedAt         time.Time `json:"updated_at,omitzero"`
}

// CampaignListOptions narrows a list of campaigns.
type CampaignListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`
	// Public lists only listed campaigns when true and only unlisted ones
	// when false.
	Public *bool `url:"public"`
	// Scope is Givebutter's own filter.
	Scope string `url:"scope"`
	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// CampaignParams is a campaign to create, or what to change on one. A
// field left zero is not sent.
type CampaignParams struct {
	// Type and Title are required when creating. Type is one of
	// CampaignTypes.
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Subtitle    string    `json:"subtitle"`
	Description string    `json:"description"`
	Goal        int64     `json:"goal"`
	EndAt       time.Time `json:"end_at"`
	Slug        string    `json:"slug"`
	Timezone    string    `json:"timezone"`
	Currency    string    `json:"currency"`
	// Settings sets the named settings and leaves the others alone.
	Settings []CampaignSettingParams `json:"settings"`

	// The rest are taken on an update only.
	Published       *bool                `json:"published"`
	Public          *bool                `json:"public"`
	ShortCode       string               `json:"short_code"`
	BeneficiaryID   int64                `json:"beneficiary_id"`
	DefaultAppealID int64                `json:"default_appeal_id"`
	Cover           *CampaignCoverParams `json:"cover"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// CampaignSettingParams sets one of a campaign's settings.
type CampaignSettingParams struct {
	Name string `json:"name"`
	// Value is sent as it is. A nil Value is not sent at all.
	Value any `json:"value"`
}

// CampaignCoverParams sets the picture or video at the top of a campaign's
// page.
type CampaignCoverParams struct {
	// Source is "upload", "youtube", "vimeo", "twitch" or "facebook", and
	// Type "image" or "video".
	Source string `json:"source"`
	Type   string `json:"type"`
	URL    string `json:"url"`
}

// CampaignsService is the campaigns endpoints, and the way to what hangs
// under a campaign: its members, teams, ticket types and discount codes.
type CampaignsService service

// List reads one page of campaigns.
func (s *CampaignsService) List(ctx context.Context, options *CampaignListOptions) (*Page[Campaign], error) {
	return list[Campaign](ctx, s.client, at("v1/campaigns"), encodeQuery(options))
}

// All walks every campaign the options match, page after page.
func (s *CampaignsService) All(ctx context.Context, options *CampaignListOptions) iter.Seq2[*Campaign, error] {
	return all[Campaign](ctx, s.client, at("v1/campaigns"), encodeQuery(options))
}

// Find reads one campaign.
func (s *CampaignsService) Find(ctx context.Context, id int64) (*Campaign, error) {
	return find[Campaign](ctx, s.client, at("v1/campaigns/%s", id), nil)
}

// Create makes a campaign.
func (s *CampaignsService) Create(ctx context.Context, params CampaignParams) (*Campaign, error) {
	return write[Campaign](ctx, s.client, http.MethodPost, at("v1/campaigns"), params, params.Extra)
}

// Update changes the fields that are set in params.
func (s *CampaignsService) Update(ctx context.Context, id int64, params CampaignParams) (*Campaign, error) {
	return write[Campaign](ctx, s.client, http.MethodPut, at("v1/campaigns/%s", id), params, params.Extra)
}

// Delete removes a campaign. One that has raised money can't be removed,
// and the error is then a ConflictError.
func (s *CampaignsService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, at("v1/campaigns/%s", id))
}

// Members is the fundraisers who joined a campaign.
func (s *CampaignsService) Members(campaignID int64) *CampaignMembersService {
	return &CampaignMembersService{client: s.client, campaignID: campaignID}
}

// Teams is the teams within a campaign.
func (s *CampaignsService) Teams(campaignID int64) *CampaignTeamsService {
	return &CampaignTeamsService{client: s.client, campaignID: campaignID}
}

// Tickets is the kinds of ticket an event campaign sells. The tickets sold
// are TicketsService's.
func (s *CampaignsService) Tickets(campaignID int64) *CampaignTicketsService {
	return &CampaignTicketsService{client: s.client, campaignID: campaignID}
}

// DiscountCodes is a campaign's discount codes.
func (s *CampaignsService) DiscountCodes(campaignID int64) *DiscountCodesService {
	return &DiscountCodesService{client: s.client, campaignID: campaignID}
}
