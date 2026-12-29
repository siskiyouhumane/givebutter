package givebutter

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// Household is the contacts who live at one address.
type Household struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	HeadContactID int64  `json:"head_contact_id"`
	AccountID     string `json:"account_id"`
	EnvelopeName  string `json:"envelope_name"`
	Note          string `json:"note"`
	// Contacts is the household's members. On a household from a list
	// each is abbreviated; on one read by id they are whole.
	Contacts  []Contact `json:"contacts"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`

	// Raw is the household as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a household as Givebutter writes one.
func (h *Household) UnmarshalJSON(data []byte) error { return decodeRecord(data, h) }

// HouseholdListOptions filters and sorts a list of households.
type HouseholdListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`

	HeadContactID int64 `url:"headContactId"`
	// Contacts narrows the list to the households these contacts are in.
	Contacts []int64 `url:"contacts"`
	// Query is a search term.
	Query      string `url:"query"`
	SortBy     string `url:"sortBy"`
	SortByDesc string `url:"sortByDesc"`

	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// HouseholdParams is a household to create, or what to change on one. A
// field left zero is not sent.
type HouseholdParams struct {
	// Name is required when creating.
	Name          string `json:"name"`
	HeadContactID int64  `json:"head_contact_id"`
	Note          string `json:"note"`
	EnvelopeName  string `json:"envelope_name"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// HouseholdsService is the households endpoints.
type HouseholdsService service

// List reads one page of households.
func (s *HouseholdsService) List(ctx context.Context, options *HouseholdListOptions) (*Page[Household], error) {
	return list[Household](ctx, s.client, at("v1/households"), encodeQuery(options))
}

// All walks every household the options match, page after page.
func (s *HouseholdsService) All(ctx context.Context, options *HouseholdListOptions) iter.Seq2[*Household, error] {
	return all[Household](ctx, s.client, at("v1/households"), encodeQuery(options))
}

// Find reads one household, with its contacts.
func (s *HouseholdsService) Find(ctx context.Context, id int64) (*Household, error) {
	return find[Household](ctx, s.client, at("v1/households/%s", id), nil)
}

// Create makes a household.
func (s *HouseholdsService) Create(ctx context.Context, params HouseholdParams) (*Household, error) {
	return write[Household](ctx, s.client, http.MethodPost, at("v1/households"), params, params.Extra)
}

// Update changes a household.
func (s *HouseholdsService) Update(ctx context.Context, id int64, params HouseholdParams) (*Household, error) {
	return write[Household](ctx, s.client, http.MethodPut, at("v1/households/%s", id), params, params.Extra)
}

// Delete removes a household.
func (s *HouseholdsService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, at("v1/households/%s", id))
}

// Contacts is the contacts in one household.
func (s *HouseholdsService) Contacts(householdID int64) *HouseholdContactsService {
	return &HouseholdContactsService{client: s.client, householdID: householdID}
}

// HouseholdContactsService is the contacts in one household. Get one from
// HouseholdsService.Contacts.
type HouseholdContactsService struct {
	client      *Client
	householdID int64
}

// List reads one page of the household's contacts.
func (s *HouseholdContactsService) List(ctx context.Context, options *ListOptions) (*Page[Contact], error) {
	return list[Contact](ctx, s.client, at("v1/households/%s/contacts", s.householdID), encodeQuery(options))
}

// All walks every contact in the household, page after page.
func (s *HouseholdContactsService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Contact, error] {
	return all[Contact](ctx, s.client, at("v1/households/%s/contacts", s.householdID), encodeQuery(options))
}

// Find reads one of the household's contacts.
func (s *HouseholdContactsService) Find(ctx context.Context, contactID int64) (*Contact, error) {
	return find[Contact](ctx, s.client, at("v1/households/%s/contacts/%s", s.householdID, contactID), nil)
}

// Add puts a contact in the household and answers the household as it then
// stands.
func (s *HouseholdContactsService) Add(ctx context.Context, contactID int64) (*Household, error) {
	if contactID <= 0 {
		return nil, fmt.Errorf("%w (got %d)", ErrBlankID, contactID)
	}
	body := map[string]any{"contact_id": contactID}
	return write[Household](ctx, s.client, http.MethodPost, at("v1/households/%s/contacts", s.householdID), nil, body)
}

// Remove takes a contact out of the household and answers the household as
// it then stands.
func (s *HouseholdContactsService) Remove(ctx context.Context, contactID int64) (*Household, error) {
	return write[Household](ctx, s.client, http.MethodDelete, at("v1/households/%s/contacts/%s", s.householdID, contactID), nil, nil)
}
