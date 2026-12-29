package givebutter

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The kinds of contact.
const (
	ContactTypeIndividual = "individual"
	ContactTypeCompany    = "company"
)

// ContactTypes lists every kind of contact.
var ContactTypes = []string{ContactTypeIndividual, ContactTypeCompany}

// Contact is a person or a company in the account.
type Contact struct {
	ID         int64  `json:"id"`
	ExternalID string `json:"external_id"`
	// Type is ContactTypeIndividual or ContactTypeCompany.
	Type          string `json:"type"`
	Prefix        string `json:"prefix"`
	FirstName     string `json:"first_name"`
	PreferredName string `json:"preferred_name"`
	MiddleName    string `json:"middle_name"`
	LastName      string `json:"last_name"`
	Suffix        string `json:"suffix"`
	Gender        string `json:"gender"`
	Pronouns      string `json:"pronouns"`
	// DOB is the date of birth as Givebutter writes it.
	DOB            string `json:"dob"`
	Company        string `json:"company"`
	Employer       string `json:"employer"`
	CompanyName    string `json:"company_name"`
	Title          string `json:"title"`
	SalutationName string `json:"salutation_name"`
	Note           string `json:"note"`

	WebsiteURL   string `json:"website_url"`
	TwitterURL   string `json:"twitter_url"`
	LinkedinURL  string `json:"linkedin_url"`
	FacebookURL  string `json:"facebook_url"`
	TiktokURL    string `json:"tiktok_url"`
	InstagramURL string `json:"instagram_url"`

	PrimaryEmail   string         `json:"primary_email"`
	PrimaryPhone   string         `json:"primary_phone"`
	Emails         []ContactPoint `json:"emails"`
	Phones         []ContactPoint `json:"phones"`
	Addresses      []Address      `json:"addresses"`
	PrimaryAddress *Address       `json:"primary_address"`

	// PointOfContact is the person who speaks for a company.
	PointOfContact      *PointOfContact     `json:"point_of_contact"`
	AssociatedCompanies []AssociatedCompany `json:"associated_companies"`
	ExternalIDs         []ExternalID        `json:"external_ids"`
	CustomFields        []CustomField       `json:"custom_fields"`
	// Tags is the contact's tags, by name.
	Tags []string `json:"tags"`

	LastDonationAmount float64      `json:"last_donation_amount"`
	Stats              ContactStats `json:"stats"`

	IsEmailSubscribed   bool `json:"is_email_subscribed"`
	IsPhoneSubscribed   bool `json:"is_phone_subscribed"`
	IsAddressSubscribed bool `json:"is_address_subscribed"`
	EmailOptIn          bool `json:"email_opt_in"`
	SMSOptIn            bool `json:"sms_opt_in"`

	// ContactSince is a date, read as midnight UTC.
	ContactSince          time.Time `json:"contact_since,omitzero"`
	AddressUnsubscribedAt time.Time `json:"address_unsubscribed_at,omitzero"`
	// ArchivedAt is zero unless the contact is archived.
	ArchivedAt time.Time `json:"archived_at,omitzero"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	UpdatedAt  time.Time `json:"updated_at,omitzero"`

	// Raw is the contact as Givebutter sent it, with every field, those
	// this library has no name for included.
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON reads a contact as Givebutter writes one.
func (c *Contact) UnmarshalJSON(data []byte) error { return decodeRecord(data, c) }

// IsCompany reports whether the contact is a company.
func (c *Contact) IsCompany() bool { return c.Type == ContactTypeCompany }

// IsIndividual reports whether the contact is a person, which is what a
// contact with no type is taken to be.
func (c *Contact) IsIndividual() bool { return !c.IsCompany() }

// IsArchived reports whether the contact has been archived.
func (c *Contact) IsArchived() bool { return !c.ArchivedAt.IsZero() }

// HasTag reports whether the contact has the tag, whatever its case.
func (c *Contact) HasTag(tag string) bool {
	for _, have := range c.Tags {
		if strings.EqualFold(have, tag) {
			return true
		}
	}
	return false
}

// ContactStats is what a contact has given.
type ContactStats struct {
	TotalContributions     float64 `json:"total_contributions"`
	RecurringContributions float64 `json:"recurring_contributions"`
}

// ContactPoint is one of a contact's email addresses or phone numbers.
type ContactPoint struct {
	// Type is its label, such as "personal" or "work".
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Address is a postal address on a contact.
type Address struct {
	ID        int64     `json:"id"`
	AccountID string    `json:"account_id"`
	Name      string    `json:"name"`
	Address1  string    `json:"address_1"`
	Address2  string    `json:"address_2"`
	City      string    `json:"city"`
	State     string    `json:"state"`
	Zipcode   string    `json:"zipcode"`
	Country   string    `json:"country"`
	Type      string    `json:"type"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// ExternalID is an id another system knows a contact or a transaction by.
type ExternalID struct {
	ID int64 `json:"id"`
	// Label names the other system.
	Label      string    `json:"label"`
	ExternalID string    `json:"external_id"`
	CreatedAt  time.Time `json:"created_at,omitzero"`
	UpdatedAt  time.Time `json:"updated_at,omitzero"`
}

// CustomField is the value of a custom field on a contact, a ticket or a
// transaction.
type CustomField struct {
	ID          int64  `json:"id"`
	FieldID     int64  `json:"field_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	// Value is whatever the field's type makes it: text, a number, a list.
	Value     any       `json:"value"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// PointOfContact is the person who speaks for a company contact.
type PointOfContact struct {
	ID         int64  `json:"id"`
	Type       string `json:"type"`
	Prefix     string `json:"prefix"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Suffix     string `json:"suffix"`
	Gender     string `json:"gender"`
	Pronouns   string `json:"pronouns"`
	DOB        string `json:"dob"`
	Employer   string `json:"employer"`
	Title      string `json:"title"`

	WebsiteURL   string `json:"website_url"`
	TwitterURL   string `json:"twitter_url"`
	LinkedinURL  string `json:"linkedin_url"`
	FacebookURL  string `json:"facebook_url"`
	TiktokURL    string `json:"tiktok_url"`
	InstagramURL string `json:"instagram_url"`

	PrimaryEmail string         `json:"primary_email"`
	PrimaryPhone string         `json:"primary_phone"`
	Emails       []ContactPoint `json:"emails"`
	Phones       []ContactPoint `json:"phones"`

	IsEmailSubscribed   bool `json:"is_email_subscribed"`
	IsPhoneSubscribed   bool `json:"is_phone_subscribed"`
	IsAddressSubscribed bool `json:"is_address_subscribed"`

	AddressUnsubscribedAt time.Time `json:"address_unsubscribed_at,omitzero"`
	ArchivedAt            time.Time `json:"archived_at,omitzero"`
	CreatedAt             time.Time `json:"created_at,omitzero"`
	UpdatedAt             time.Time `json:"updated_at,omitzero"`
	FirstTimeSupporterAt  time.Time `json:"first_time_supporter_at,omitzero"`
}

// AssociatedCompany is a company a person is associated with.
type AssociatedCompany struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	CompanyName string `json:"company_name"`
	NameDisplay string `json:"name_display"`
	Title       string `json:"title"`
	Note        string `json:"note"`
	ImageURL    string `json:"image_url"`

	WebsiteURL   string `json:"website_url"`
	TwitterURL   string `json:"twitter_url"`
	LinkedinURL  string `json:"linkedin_url"`
	FacebookURL  string `json:"facebook_url"`
	TiktokURL    string `json:"tiktok_url"`
	InstagramURL string `json:"instagram_url"`

	PrimaryEmail   string         `json:"primary_email"`
	PrimaryPhone   string         `json:"primary_phone"`
	Emails         []ContactPoint `json:"emails"`
	Phones         []ContactPoint `json:"phones"`
	Addresses      []Address      `json:"addresses"`
	PrimaryAddress *Address       `json:"primary_address"`

	IsEmailSubscribed   bool `json:"is_email_subscribed"`
	IsPhoneSubscribed   bool `json:"is_phone_subscribed"`
	IsAddressSubscribed bool `json:"is_address_subscribed"`

	AddressUnsubscribedAt time.Time `json:"address_unsubscribed_at,omitzero"`
	ArchivedAt            time.Time `json:"archived_at,omitzero"`
	CreatedAt             time.Time `json:"created_at,omitzero"`
	UpdatedAt             time.Time `json:"updated_at,omitzero"`
	FirstTimeSupporterAt  time.Time `json:"first_time_supporter_at,omitzero"`
}

// ContactListOptions filters and sorts a list of contacts.
type ContactListOptions struct {
	Page    int `url:"page"`
	PerPage int `url:"per_page"`

	// Type is ContactTypeIndividual or ContactTypeCompany.
	Type string `url:"type"`

	CreatedAfter  time.Time `url:"createdAfter"`
	CreatedBefore time.Time `url:"createdBefore"`
	UpdatedAfter  time.Time `url:"updatedAfter"`
	UpdatedBefore time.Time `url:"updatedBefore"`

	TotalContributionsMin     *float64 `url:"totalContributionsMin"`
	TotalContributionsMax     *float64 `url:"totalContributionsMax"`
	RecurringContributionsMin *float64 `url:"recurringContributionsMin"`
	RecurringContributionsMax *float64 `url:"recurringContributionsMax"`

	Tags []string `url:"tags"`
	// Email finds the contacts holding any of these addresses, which
	// Givebutter matches whole, ignoring case, against every address on a
	// contact. PrimaryEmail looks at the primary address alone.
	Email        []string `url:"email"`
	PrimaryEmail string   `url:"primaryEmail"`
	FirstName    string   `url:"firstName"`
	LastName     string   `url:"lastName"`

	// SortBy and SortByDesc take name_or_company, primary_email,
	// point_of_contact, created_at, total_contributions,
	// recurring_contributions or last_donation_amount.
	SortBy     string `url:"sortBy"`
	SortByDesc string `url:"sortByDesc"`

	// Extra is sent in the query as well: see ListOptions.
	Extra url.Values `url:"-"`
}

// ContactEmailParams is an email address to put on a contact.
type ContactEmailParams struct {
	Value     string `json:"value"`
	Type      string `json:"type"`
	IsPrimary *bool  `json:"is_primary"`
}

// ContactPhoneParams is a phone number to put on a contact.
type ContactPhoneParams struct {
	Value     string `json:"value"`
	Type      string `json:"type"`
	IsPrimary *bool  `json:"is_primary"`
}

// ContactAddressParams is a postal address to put on a contact.
type ContactAddressParams struct {
	// ID names an address the contact already has, on an update.
	ID        int64  `json:"id"`
	Address1  string `json:"address_1"`
	Address2  string `json:"address_2"`
	City      string `json:"city"`
	State     string `json:"state"`
	Zipcode   string `json:"zipcode"`
	Country   string `json:"country"`
	IsPrimary *bool  `json:"is_primary"`
}

// ContactCreateParams is a contact to create. A field left zero is not
// sent.
type ContactCreateParams struct {
	// Type is ContactTypeIndividual or ContactTypeCompany. A person needs a first
	// and last name, a company a CompanyName.
	Type          string `json:"type"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	MiddleName    string `json:"middle_name"`
	PreferredName string `json:"preferred_name"`
	Prefix        string `json:"prefix"`
	Suffix        string `json:"suffix"`
	Gender        string `json:"gender"`
	Pronouns      string `json:"pronouns"`
	DOB           string `json:"dob"`
	CompanyName   string `json:"company_name"`
	Company       string `json:"company"`
	Employer      string `json:"employer"`
	Title         string `json:"title"`
	Note          string `json:"note"`
	ExternalID    string `json:"external_id"`

	PrimaryEmail string `json:"primary_email"`
	PrimaryPhone string `json:"primary_phone"`
	// Emails and Phones are further addresses and numbers.
	Emails []ContactEmailParams `json:"emails"`
	Phones []ContactPhoneParams `json:"phones"`

	// Address1 to Country are one postal address, written flat; Addresses
	// takes any number.
	Address1  string                 `json:"address_1"`
	Address2  string                 `json:"address_2"`
	City      string                 `json:"city"`
	State     string                 `json:"state"`
	Zipcode   string                 `json:"zipcode"`
	Country   string                 `json:"country"`
	Addresses []ContactAddressParams `json:"addresses"`

	TwitterURL   string `json:"twitter_url"`
	LinkedinURL  string `json:"linkedin_url"`
	FacebookURL  string `json:"facebook_url"`
	TiktokURL    string `json:"tiktok_url"`
	InstagramURL string `json:"instagram_url"`

	EmailSubscription   *bool `json:"email_subscription"`
	PhoneSubscription   *bool `json:"phone_subscription"`
	AddressSubscription *bool `json:"address_subscription"`

	// Tags are added to the contact, which matters when Givebutter matches
	// the request to a contact it already has.
	Tags []string `json:"tags"`
	// ContactSince is a day, sent as the date it shows in its own zone.
	ContactSince time.Time `json:"contact_since" as:"date"`

	// ForceCreate makes a new contact even when Givebutter would match an
	// existing one by email or phone.
	ForceCreate bool `json:"force_create"`

	// Extra is sent as well, for a field this struct has none for (custom
	// fields are one) or one to send as null. It wins over a field of the
	// same name.
	Extra map[string]any `json:"-"`
}

// ContactUpdateParams is what to change on a contact. A field left zero is
// not sent, and so not changed.
type ContactUpdateParams struct {
	// FirstName and LastName are wanted on every update of a person, and
	// CompanyName on every update of a company, changed or not.
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	CompanyName   string `json:"company_name"`
	Type          string `json:"type"`
	MiddleName    string `json:"middle_name"`
	PreferredName string `json:"preferred_name"`
	Prefix        string `json:"prefix"`
	Suffix        string `json:"suffix"`
	Gender        string `json:"gender"`
	Pronouns      string `json:"pronouns"`
	DOB           string `json:"dob"`
	Company       string `json:"company"`
	Employer      string `json:"employer"`
	Title         string `json:"title"`
	Note          string `json:"note"`
	Bio           string `json:"bio"`
	ExternalID    string `json:"external_id"`

	WebsiteURL  string `json:"website_url"`
	TwitterURL  string `json:"twitter_url"`
	LinkedinURL string `json:"linkedin_url"`
	FacebookURL string `json:"facebook_url"`
	TiktokURL   string `json:"tiktok_url"`

	// Emails, Phones and Addresses are added to what the contact holds.
	Emails    []ContactEmailParams   `json:"emails"`
	Phones    []ContactPhoneParams   `json:"phones"`
	Addresses []ContactAddressParams `json:"addresses"`
	// RemoveEmails, RemovePhones and RemoveAddressIDs take away.
	RemoveEmails     []string `json:"remove_emails"`
	RemovePhones     []string `json:"remove_phones"`
	RemoveAddressIDs []int64  `json:"remove_address_ids"`

	EmailOptIn          *bool `json:"email_opt_in"`
	SMSOptIn            *bool `json:"sms_opt_in"`
	AddressSubscription *bool `json:"address_subscription"`

	// Tags replaces the contact's whole set of tags. AddTags keeps the
	// ones it has.
	Tags []string `json:"tags"`
	// ContactSince is a day, sent as the date it shows in its own zone.
	ContactSince time.Time `json:"contact_since" as:"date"`

	// Extra is sent as well: see ContactCreateParams.
	Extra map[string]any `json:"-"`
}

// ContactsService is the contacts endpoints: the people and companies in
// the account.
type ContactsService service

// List reads one page of contacts.
func (s *ContactsService) List(ctx context.Context, options *ContactListOptions) (*Page[Contact], error) {
	return list[Contact](ctx, s.client, at("v1/contacts"), encodeQuery(options))
}

// All walks every contact the options match, page after page.
func (s *ContactsService) All(ctx context.Context, options *ContactListOptions) iter.Seq2[*Contact, error] {
	return all[Contact](ctx, s.client, at("v1/contacts"), encodeQuery(options))
}

// Find reads one contact.
func (s *ContactsService) Find(ctx context.Context, id int64) (*Contact, error) {
	return find[Contact](ctx, s.client, at("v1/contacts/%s", id), nil)
}

// Create makes a contact, or finds one: Givebutter matches a new contact
// against the emails and phone numbers it already has and answers the
// existing contact when one matches. ForceCreate makes a new one
// regardless.
func (s *ContactsService) Create(ctx context.Context, params ContactCreateParams) (*Contact, error) {
	return write[Contact](ctx, s.client, http.MethodPost, at("v1/contacts"), params, params.Extra)
}

// Update changes the fields that are set in params and answers the contact
// as it now stands.
func (s *ContactsService) Update(ctx context.Context, id int64, params ContactUpdateParams) (*Contact, error) {
	return write[Contact](ctx, s.client, http.MethodPut, at("v1/contacts/%s", id), params, params.Extra)
}

// Archive archives the contact, which is what Givebutter's API does when
// asked to delete one. Restore brings it back.
func (s *ContactsService) Archive(ctx context.Context, id int64) error {
	return remove(ctx, s.client, at("v1/contacts/%s", id))
}

// Restore brings an archived contact back.
func (s *ContactsService) Restore(ctx context.Context, id int64) (*Contact, error) {
	return write[Contact](ctx, s.client, http.MethodPatch, at("v1/contacts/%s/restore", id), nil, nil)
}

// AddTags adds tags to a contact and leaves its others alone. Tags are
// matched by name, and one Givebutter does not know is made. Givebutter
// wants at least one.
func (s *ContactsService) AddTags(ctx context.Context, id int64, tags ...string) (*Contact, error) {
	return s.tag(ctx, id, "add", tags)
}

// RemoveTags takes tags off a contact.
func (s *ContactsService) RemoveTags(ctx context.Context, id int64, tags ...string) (*Contact, error) {
	return s.tag(ctx, id, "remove", tags)
}

// SyncTags makes tags the contact's whole set, removing any not listed.
func (s *ContactsService) SyncTags(ctx context.Context, id int64, tags ...string) (*Contact, error) {
	return s.tag(ctx, id, "sync", tags)
}

func (s *ContactsService) tag(ctx context.Context, id int64, action string, tags []string) (*Contact, error) {
	if tags == nil {
		tags = []string{}
	}
	body := map[string]any{"tags": tags}
	return write[Contact](ctx, s.client, http.MethodPost, at("v1/contacts/%s/tags/"+action, id), nil, body)
}

// Activities is the timeline of one contact.
func (s *ContactsService) Activities(contactID int64) *ContactActivitiesService {
	return &ContactActivitiesService{client: s.client, contactID: contactID}
}
