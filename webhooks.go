package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"time"
)

// The events a webhook can subscribe to.
const (
	EventCampaignCreated      = "campaign.created"
	EventCampaignUpdated      = "campaign.updated"
	EventTicketCreated        = "ticket.created"
	EventTransactionSucceeded = "transaction.succeeded"
	EventContactCreated       = "contact.created"
	EventPlanCanceled         = "plan.canceled"
	EventPlanCreated          = "plan.created"
	EventPlanFailed           = "plan.failed"
	EventPlanPaused           = "plan.paused"
	EventPlanResumed          = "plan.resumed"
	EventPlanUpdated          = "plan.updated"
	EventRefundCreated        = "refund.created"
)

// WebhookEvents lists every event a webhook can subscribe to.
var WebhookEvents = []string{
	EventCampaignCreated, EventCampaignUpdated, EventTicketCreated, EventTransactionSucceeded, EventContactCreated,
	EventPlanCanceled, EventPlanCreated, EventPlanFailed, EventPlanPaused, EventPlanResumed, EventPlanUpdated,
	EventRefundCreated,
}

// Webhook is a subscription: an address Givebutter calls when one of the
// events happens.
type Webhook struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
	// Events is drawn from WebhookEvents.
	Events                []string  `json:"events"`
	Enabled               bool      `json:"enabled"`
	Signature             string    `json:"signature"`
	LastStatus            string    `json:"last_status"`
	LastStatusDescription string    `json:"last_status_description"`
	LastUsedAt            time.Time `json:"last_used_at,omitzero"`
	CreatedAt             time.Time `json:"created_at,omitzero"`
	UpdatedAt             time.Time `json:"updated_at,omitzero"`

	// Raw is the webhook as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a webhook as Givebutter writes one.
func (w *Webhook) UnmarshalJSON(data []byte) error { return decodeRecord(data, w) }

// WebhookActivity is one delivery a webhook made.
type WebhookActivity struct {
	ID                string `json:"id"`
	WebhookID         string `json:"webhook_id"`
	Status            string `json:"status"`
	StatusDescription string `json:"status_description"`
	Event             string `json:"event"`
	URL               string `json:"url"`
	// Payload is what was sent and Response what came back, kept as
	// Givebutter recorded them.
	Payload   json.RawMessage `json:"payload"`
	Response  json.RawMessage `json:"response"`
	CreatedAt time.Time       `json:"created_at,omitzero"`
	UpdatedAt time.Time       `json:"updated_at,omitzero"`

	// Raw is the delivery as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a delivery as Givebutter writes one.
func (a *WebhookActivity) UnmarshalJSON(data []byte) error { return decodeRecord(data, a) }

// WebhookParams is a webhook to create, or what to change on one. A field
// left zero is not sent.
type WebhookParams struct {
	// URL and Events are required, on an update too. Events is drawn from
	// WebhookEvents.
	URL     string   `json:"url"`
	Events  []string `json:"events"`
	Name    string   `json:"name"`
	Enabled *bool    `json:"enabled"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// WebhooksService is the webhooks endpoints, and the way to the log of
// each webhook's deliveries.
type WebhooksService service

// List reads one page of webhooks.
func (s *WebhooksService) List(ctx context.Context, options *ListOptions) (*Page[Webhook], error) {
	return list[Webhook](ctx, s.client, at("v1/webhooks"), encodeQuery(options))
}

// All walks every webhook, page after page.
func (s *WebhooksService) All(ctx context.Context, options *ListOptions) iter.Seq2[*Webhook, error] {
	return all[Webhook](ctx, s.client, at("v1/webhooks"), encodeQuery(options))
}

// Find reads one webhook.
func (s *WebhooksService) Find(ctx context.Context, id string) (*Webhook, error) {
	return find[Webhook](ctx, s.client, at("v1/webhooks/%s", id), nil)
}

// Create makes a webhook.
func (s *WebhooksService) Create(ctx context.Context, params WebhookParams) (*Webhook, error) {
	return write[Webhook](ctx, s.client, http.MethodPost, at("v1/webhooks"), params, params.Extra)
}

// Update changes a webhook.
func (s *WebhooksService) Update(ctx context.Context, id string, params WebhookParams) (*Webhook, error) {
	return write[Webhook](ctx, s.client, http.MethodPut, at("v1/webhooks/%s", id), params, params.Extra)
}

// Delete removes a webhook.
func (s *WebhooksService) Delete(ctx context.Context, id string) error {
	return remove(ctx, s.client, at("v1/webhooks/%s", id))
}

// Activities is the deliveries one webhook has made.
func (s *WebhooksService) Activities(webhookID string) *WebhookActivitiesService {
	return &WebhookActivitiesService{client: s.client, webhookID: webhookID}
}

// WebhookActivitiesService is the deliveries one webhook has made, which
// can only be read. Get one from WebhooksService.Activities.
type WebhookActivitiesService struct {
	client    *Client
	webhookID string
}

// List reads one page of the webhook's deliveries.
func (s *WebhookActivitiesService) List(ctx context.Context, options *ListOptions) (*Page[WebhookActivity], error) {
	return list[WebhookActivity](ctx, s.client, at("v1/webhooks/%s/activities", s.webhookID), encodeQuery(options))
}

// All walks every delivery the webhook has made, page after page.
func (s *WebhookActivitiesService) All(ctx context.Context, options *ListOptions) iter.Seq2[*WebhookActivity, error] {
	return all[WebhookActivity](ctx, s.client, at("v1/webhooks/%s/activities", s.webhookID), encodeQuery(options))
}

// Find reads one delivery.
func (s *WebhookActivitiesService) Find(ctx context.Context, id string) (*WebhookActivity, error) {
	return find[WebhookActivity](ctx, s.client, at("v1/webhooks/%s/activities/%s", s.webhookID, id), nil)
}
