package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// The ways a transaction can be paid, as its Method names them.
const (
	MethodACH              = "ach"
	MethodCard             = "card"
	MethodCash             = "cash"
	MethodCheck            = "check"
	MethodDigitalWallet    = "digital_wallet"
	MethodDonorAdvisedFund = "donor_advised_fund"
	MethodPaypal           = "paypal"
	MethodVenmo            = "venmo"
	MethodCashapp          = "cashapp"
	MethodTerminal         = "terminal"
	MethodStock            = "stock"
	MethodInKind           = "in-kind"
	MethodProperty         = "property"
	MethodOther            = "other"
	MethodNone             = "none"
)

// PaymentMethods lists every way a transaction can be paid.
var PaymentMethods = []string{
	MethodACH, MethodCard, MethodCash, MethodCheck, MethodDigitalWallet, MethodDonorAdvisedFund, MethodPaypal,
	MethodVenmo, MethodCashapp, MethodTerminal, MethodStock, MethodInKind, MethodProperty, MethodOther, MethodNone,
}

// The kinds of dedication.
const (
	DedicationTypeInMemoryOf = "in_memory_of"
	DedicationTypeInHonorOf  = "in_honor_of"
)

// DedicationTypes lists every kind of dedication.
var DedicationTypes = []string{DedicationTypeInMemoryOf, DedicationTypeInHonorOf}

// Transaction is a payment: a gift, a ticket sale, or an offline payment
// recorded by hand.
type Transaction struct {
	ID string `json:"id"`
	// Number is the number the dashboard shows.
	Number        string `json:"number"`
	CampaignID    int64  `json:"campaign_id"`
	CampaignCode  string `json:"campaign_code"`
	CampaignTitle string `json:"campaign_title"`
	PlanID        string `json:"plan_id"`
	PledgeID      int64  `json:"pledge_id"`
	TeamID        int64  `json:"team_id"`
	TeamName      string `json:"team_name"`
	MemberID      int64  `json:"member_id"`
	MemberName    string `json:"member_name"`
	FundID        string `json:"fund_id"`
	FundCode      string `json:"fund_code"`
	// PayoutID is a number, where a Payout's own ID is a string.
	PayoutID int64 `json:"payout_id"`

	ContactID   int64               `json:"contact_id"`
	FirstName   string              `json:"first_name"`
	LastName    string              `json:"last_name"`
	CompanyName string              `json:"company_name"`
	Company     string              `json:"company"`
	Email       string              `json:"email"`
	Phone       string              `json:"phone"`
	Address     *TransactionAddress `json:"address"`

	Status string `json:"status"`
	// Method is one of PaymentMethods, and PaymentMethod Givebutter's
	// wider word for it.
	Method        string `json:"method"`
	PaymentMethod string `json:"payment_method"`
	CheckNumber   string `json:"check_number"`
	InternalNote  string `json:"internal_note"`

	// Amount leaves out a fee the donor chose to cover: a gift of 15 with
	// its fee covered reads Amount 15, FeeCovered 0.76, Donated 15.
	Amount                float64 `json:"amount"`
	Fee                   float64 `json:"fee"`
	FeeCovered            float64 `json:"fee_covered"`
	Donated               float64 `json:"donated"`
	Payout                float64 `json:"payout"`
	FairMarketValueAmount float64 `json:"fair_market_value_amount"`
	TaxDeductibleAmount   float64 `json:"tax_deductible_amount"`
	Currency              string  `json:"currency"`
	Timezone              string  `json:"timezone"`

	// IsOffline is true only for a payment entered as offline in the
	// dashboard: one made through the API reads false.
	IsOffline          bool `json:"is_offline"`
	IsRecurring        bool `json:"is_recurring"`
	Captured           bool `json:"captured"`
	Refunded           bool `json:"refunded"`
	CommunicationOptIn bool `json:"communication_opt_in"`

	GivingSpace *GivingSpace `json:"giving_space"`
	Dedication  *Dedication  `json:"dedication"`
	// ExternalID is the id another system knows the transaction by, set
	// when it was created.
	ExternalID   *ExternalID   `json:"external_id"`
	LineItems    []LineItem    `json:"line_items"`
	CustomFields []CustomField `json:"custom_fields"`
	// Transactions is the payments captured under this one. Each carries
	// only the fields about the money.
	Transactions []Transaction `json:"transactions"`

	UTMParameters   map[string]any `json:"utm_parameters"`
	AttributionData map[string]any `json:"attribution_data"`
	SessionID       string         `json:"session_id"`

	TransactedAt     time.Time `json:"transacted_at,omitzero"`
	CheckDepositedAt time.Time `json:"check_deposited_at,omitzero"`
	CapturedAt       time.Time `json:"captured_at,omitzero"`
	RefundedAt       time.Time `json:"refunded_at,omitzero"`
	CreatedAt        time.Time `json:"created_at,omitzero"`
	UpdatedAt        time.Time `json:"updated_at,omitzero"`

	// Raw is the transaction as Givebutter sent it.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a transaction as Givebutter writes one.
func (t *Transaction) UnmarshalJSON(data []byte) error { return decodeRecord(data, t) }

// TransactionAddress is the billing address given with a transaction.
type TransactionAddress struct {
	Address1 string `json:"address_1"`
	Address2 string `json:"address_2"`
	City     string `json:"city"`
	State    string `json:"state"`
	Zipcode  string `json:"zipcode"`
	Country  string `json:"country"`
	Company  string `json:"company"`
}

// LineItem is one item within a transaction: a donation, a ticket, a fee.
type LineItem struct {
	Type        string    `json:"type"`
	Subtype     string    `json:"subtype"`
	Description string    `json:"description"`
	Quantity    int64     `json:"quantity"`
	Price       float64   `json:"price"`
	Discount    float64   `json:"discount"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"created_at,omitzero"`
	UpdatedAt   time.Time `json:"updated_at,omitzero"`
}

// GivingSpace is the giving space a transaction was made in.
type GivingSpace struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Amount    float64   `json:"amount"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// Dedication says who a gift was made in honour or memory of.
type Dedication struct {
	// Type is DedicationTypeInMemoryOf or DedicationTypeInHonorOf.
	Type string `json:"type"`
	Name string `json:"name"`
	// Recipient is who is told of the gift.
	Recipient DedicationRecipient `json:"recipient"`
	CreatedAt time.Time           `json:"created_at,omitzero"`
	UpdatedAt time.Time           `json:"updated_at,omitzero"`
}

// DedicationRecipient is the person told of a dedicated gift.
type DedicationRecipient struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// TransactionListOptions filters and sorts a list of transactions.
type TransactionListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`

	TransactedAfter      time.Time `url:"transactedAfter"`
	TransactedBefore     time.Time `url:"transactedBefore"`
	CreatedAfter         time.Time `url:"createdAfter"`
	CreatedBefore        time.Time `url:"createdBefore"`
	UpdatedAfter         time.Time `url:"updatedAfter"`
	UpdatedBefore        time.Time `url:"updatedBefore"`
	CheckDepositedAfter  time.Time `url:"checkDepositedAfter"`
	CheckDepositedBefore time.Time `url:"checkDepositedBefore"`

	// Contacts narrows the list to these contacts' transactions.
	Contacts []int64 `url:"contacts"`
	// Method is one of PaymentMethods.
	Method string `url:"method"`
	// Scope is "all", "benefiting" or "chapters".
	Scope string `url:"scope"`
	// SortBy and SortByDesc take amount, transacted_at, created_at or
	// contact_name.
	SortBy     string `url:"sortBy"`
	SortByDesc string `url:"sortByDesc"`

	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// TransactionCreateParams is an offline transaction to record. A field
// left zero is not sent.
//
// Method, TransactedAt and Amount are required, and Givebutter wants a
// campaign (CampaignCode) and a contact: ContactID, or a FirstName,
// LastName and Email for it to match or create. TransactedAt must be in
// the past.
//
// A transaction made here can't be changed or deleted through the API
// afterwards.
type TransactionCreateParams struct {
	// Method is one of PaymentMethods.
	Method       string    `json:"method"`
	TransactedAt time.Time `json:"transacted_at"`
	Amount       float64   `json:"amount"`
	Timezone     string    `json:"timezone"`

	CampaignCode   string `json:"campaign_code"`
	CampaignTitle  string `json:"campaign_title"`
	CampaignTeamID int64  `json:"campaign_team_id"`
	TeamMemberID   int64  `json:"team_member_id"`
	FundCode       string `json:"fund_code"`

	ContactID           int64     `json:"contact_id"`
	ContactExternalID   string    `json:"contact_external_id"`
	ContactContactSince time.Time `json:"contact_contact_since" as:"date"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	Company             string    `json:"company"`
	Email               string    `json:"email"`
	Phone               string    `json:"phone"`
	Address1            string    `json:"address_1"`
	Address2            string    `json:"address_2"`
	City                string    `json:"city"`
	State               string    `json:"state"`
	Zipcode             string    `json:"zipcode"`
	Country             string    `json:"country"`

	// ExternalID and ExternalLabel are the id another system knows the
	// transaction by and that system's name. They are stored and returned,
	// and can't be changed afterwards.
	ExternalID    string `json:"external_id"`
	ExternalLabel string `json:"external_label"`
	InternalNote  string `json:"internal_note"`

	FeeCovered    float64 `json:"fee_covered"`
	PlatformFee   float64 `json:"platform_fee"`
	ProcessingFee float64 `json:"processing_fee"`

	CheckNumber      string    `json:"check_number"`
	CheckDepositedAt time.Time `json:"check_deposited_at"`
	MarkDeposited    *bool     `json:"mark_deposited"`
	AcknowledgedAt   time.Time `json:"acknowledged_at"`

	// DedicationType is DedicationTypeInMemoryOf or DedicationTypeInHonorOf.
	DedicationType           string `json:"dedication_type"`
	DedicationName           string `json:"dedication_name"`
	DedicationRecipientName  string `json:"dedication_recipient_name"`
	DedicationRecipientEmail string `json:"dedication_recipient_email"`

	GivingSpaceMessage string `json:"giving_space_message"`
	HideName           *bool  `json:"hide_name"`
	Anonymous          *bool  `json:"anonymous"`

	AppealCode   string `json:"appeal_code"`
	AppealName   string `json:"appeal_name"`
	AppealStatus string `json:"appeal_status"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// TransactionUpdateParams is what to change on a transaction. A field left
// zero is not sent.
type TransactionUpdateParams struct {
	InternalNote     string    `json:"internal_note"`
	CheckNumber      string    `json:"check_number"`
	CheckDepositedAt time.Time `json:"check_deposited_at"`
	Method           string    `json:"method"`
	TransactedAt     time.Time `json:"transacted_at"`
	CampaignID       int64     `json:"campaign_id"`
	FundID           string    `json:"fund_id"`
	TeamID           int64     `json:"team_id"`
	CampaignMemberID int64     `json:"campaign_member_id"`
	// Dedication replaces the transaction's dedication.
	Dedication *DedicationParams `json:"dedication"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// DedicationParams is a dedication to put on a transaction.
type DedicationParams struct {
	// Type is DedicationTypeInMemoryOf or DedicationTypeInHonorOf.
	Type           string `json:"type"`
	Name           string `json:"name"`
	RecipientName  string `json:"recipient_name"`
	RecipientEmail string `json:"recipient_email"`
}

// TransactionsService is the transactions endpoints: every gift, ticket
// sale and offline payment.
type TransactionsService service

// List reads one page of transactions.
func (s *TransactionsService) List(ctx context.Context, options *TransactionListOptions) (*Page[Transaction], error) {
	return list[Transaction](ctx, s.client, at("v1/transactions"), encodeQuery(options))
}

// All walks every transaction the options match, page after page.
func (s *TransactionsService) All(ctx context.Context, options *TransactionListOptions) iter.Seq2[*Transaction, error] {
	return all[Transaction](ctx, s.client, at("v1/transactions"), encodeQuery(options))
}

// Find reads one transaction.
func (s *TransactionsService) Find(ctx context.Context, id string) (*Transaction, error) {
	return find[Transaction](ctx, s.client, at("v1/transactions/%s", id), nil)
}

// Create records an offline transaction: see TransactionCreateParams for
// what Givebutter wants, and for why to be sure of it first.
func (s *TransactionsService) Create(ctx context.Context, params TransactionCreateParams) (*Transaction, error) {
	return write[Transaction](ctx, s.client, http.MethodPost, at("v1/transactions"), params, params.Extra)
}

// Update changes a transaction. Givebutter allows it only for one entered
// as an offline payment in the dashboard: for any made through the API the
// error is a ValidationError.
func (s *TransactionsService) Update(ctx context.Context, id string, params TransactionUpdateParams) (*Transaction, error) {
	return write[Transaction](ctx, s.client, http.MethodPut, at("v1/transactions/%s", id), params, params.Extra)
}
