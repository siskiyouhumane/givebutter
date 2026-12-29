package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// The kinds of activity that can be added to a contact's timeline.
// Givebutter logs many more kinds itself, which a list also returns.
const (
	ActivityTypeEmail             = "email"
	ActivityTypeMeeting           = "meeting"
	ActivityTypeNote              = "note"
	ActivityTypePhoneCall         = "phone_call"
	ActivityTypeSMS               = "sms"
	ActivityTypeCompletedTask     = "completed_task"
	ActivityTypeVolunteerActivity = "volunteer_activity"
)

// ContactActivityTypes lists the kinds of activity that can be added.
var ContactActivityTypes = []string{
	ActivityTypeEmail, ActivityTypeMeeting, ActivityTypeNote, ActivityTypePhoneCall, ActivityTypeSMS, ActivityTypeCompletedTask,
	ActivityTypeVolunteerActivity,
}

// ContactActivity is a line in a contact's timeline: a note, a call, a
// meeting, or something Givebutter logged itself.
type ContactActivity struct {
	ID     int64  `json:"id"`
	Type   string `json:"type"`
	Source string `json:"source"`
	// Data is what the activity holds, which depends on its Type. A note
	// keeps its text under "note".
	Data map[string]any `json:"data"`
	// Resource is the record the activity is about, when there is one, as
	// Givebutter sent it, and ResourceType says what it is: "transaction",
	// "plan", "ticket", "message" and so on.
	Resource     json.RawMessage `json:"resource"`
	ResourceType string          `json:"resource_type"`
	CreatedBy    *User           `json:"created_by"`
	OccurredAt   time.Time       `json:"occurred_at,omitzero"`
	CreatedAt    time.Time       `json:"created_at,omitzero"`
	UpdatedAt    time.Time       `json:"updated_at,omitzero"`

	// Raw is the activity as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads an activity as Givebutter writes one.
func (a *ContactActivity) UnmarshalJSON(data []byte) error { return decodeRecord(data, a) }

// User is a user of the Givebutter dashboard, as named on what they did.
type User struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

// ContactActivityListOptions narrows a list of activities.
type ContactActivityListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`
	// Type narrows the list to one kind of activity.
	Type string `url:"type"`
	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// ContactActivityParams is an activity to add, or what to change on one. A
// field left zero is not sent.
type ContactActivityParams struct {
	// Type is required when adding: one of ContactActivityTypes.
	Type string `json:"type"`
	Note string `json:"note"`
	// Subject is accepted by Givebutter but not returned.
	Subject    string    `json:"subject"`
	OccurredAt time.Time `json:"occurred_at"`
	Timezone   string    `json:"timezone"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// ContactActivitiesService is the timeline of one contact. Get one from
// ContactsService.Activities.
type ContactActivitiesService struct {
	client    *Client
	contactID int64
}

// List reads one page of the contact's activities.
func (s *ContactActivitiesService) List(ctx context.Context, options *ContactActivityListOptions) (*Page[ContactActivity], error) {
	return list[ContactActivity](ctx, s.client, at("v1/contacts/%s/activities", s.contactID), encodeQuery(options))
}

// All walks every activity the options match, page after page.
func (s *ContactActivitiesService) All(ctx context.Context, options *ContactActivityListOptions) iter.Seq2[*ContactActivity, error] {
	return all[ContactActivity](ctx, s.client, at("v1/contacts/%s/activities", s.contactID), encodeQuery(options))
}

// Find reads one activity.
func (s *ContactActivitiesService) Find(ctx context.Context, id int64) (*ContactActivity, error) {
	return find[ContactActivity](ctx, s.client, s.at(id), nil)
}

// Create adds an activity to the contact's timeline.
func (s *ContactActivitiesService) Create(ctx context.Context, params ContactActivityParams) (*ContactActivity, error) {
	return write[ContactActivity](ctx, s.client, http.MethodPost, at("v1/contacts/%s/activities", s.contactID), params, params.Extra)
}

// Update changes an activity.
func (s *ContactActivitiesService) Update(ctx context.Context, id int64, params ContactActivityParams) (*ContactActivity, error) {
	return write[ContactActivity](ctx, s.client, http.MethodPut, s.at(id), params, params.Extra)
}

// Delete removes an activity from the timeline.
func (s *ContactActivitiesService) Delete(ctx context.Context, id int64) error {
	return remove(ctx, s.client, s.at(id))
}

func (s *ContactActivitiesService) at(id int64) target {
	return at("v1/contacts/%s/activities/%s", s.contactID, id)
}
