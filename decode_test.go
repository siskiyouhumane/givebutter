package givebutter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// read decodes a record of type T from JSON, as an answer from the API is.
func read[T any](t *testing.T, body string) *T {
	t.Helper()
	record := new(T)
	if err := decodeRecord([]byte(body), record); err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	return record
}

func TestDocumentedFieldsAreTypedAndEveryFieldIsInRaw(t *testing.T) {
	contact := read[Contact](t, `{"id":7,"first_name":"Pat","something_new":"kept"}`)

	equal(t, contact.ID, 7)
	equal(t, contact.FirstName, "Pat")
	equal(t, contact.LastName, "")
	var all map[string]any
	if err := json.Unmarshal(contact.Raw, &all); err != nil {
		t.Fatal(err)
	}
	equal(t, all["something_new"], any("kept"))
}

func TestTimesAreReadInEveryFormatGivebutterWrites(t *testing.T) {
	contact := read[Contact](t, `{"created_at":"2024-01-02T03:04:05+00:00","updated_at":"2024-01-02T03:04:05.123456Z",
		"contact_since":"2024-01-02","archived_at":null,"address_unsubscribed_at":""}`)
	event := read[CampaignEvent](t, `{"start_at":"2024-06-01 18:00:00","end_at":"2024-06-01T20:00:00-07:00"}`)

	equal(t, contact.CreatedAt.UTC(), time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC))
	equal(t, contact.UpdatedAt.UTC(), time.Date(2024, 1, 2, 3, 4, 5, 123456000, time.UTC))
	equal(t, contact.ContactSince, time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC))
	equal(t, contact.ArchivedAt.IsZero(), true)
	equal(t, contact.AddressUnsubscribedAt.IsZero(), true)
	equal(t, contact.IsArchived(), false)
	equal(t, event.StartAt, time.Date(2024, 6, 1, 18, 0, 0, 0, time.UTC))
	equal(t, event.EndAt.UTC(), time.Date(2024, 6, 2, 3, 0, 0, 0, time.UTC))
	equal(t, read[Contact](t, `{"archived_at":"2024-01-02T03:04:05Z"}`).IsArchived(), true)
}

func TestFlagsReadTrueFromEverySpelling(t *testing.T) {
	for body, want := range map[string]bool{
		`{"is_email_subscribed":true}`: true, `{"is_email_subscribed":1}`: true, `{"is_email_subscribed":"1"}`: true,
		`{"is_email_subscribed":" True "}`: true, `{"is_email_subscribed":false}`: false, `{"is_email_subscribed":0}`: false,
		`{"is_email_subscribed":"false"}`: false, `{"is_email_subscribed":"0"}`: false, `{"is_email_subscribed":""}`: false,
		`{"is_email_subscribed":null}`: false, `{}`: false,
	} {
		if got := read[Contact](t, body).IsEmailSubscribed; got != want {
			t.Errorf("%s: got %v, want %v", body, got, want)
		}
	}
	equal(t, read[Webhook](t, `{"enabled":true}`).Enabled, true)
}

func TestNumbersAndIDsAreReadBareOrInQuotes(t *testing.T) {
	transaction := read[Transaction](t, `{"id":123,"number":456,"contact_id":"42","campaign_id":7.0,"pledge_id":null,
		"amount":"25.00","fee":0.76,"donated":15,"payout":"","payout_id":88,"check_number":1001}`)

	equal(t, transaction.ID, "123")
	equal(t, transaction.Number, "456")
	equal(t, transaction.ContactID, 42)
	equal(t, transaction.CampaignID, 7)
	equal(t, transaction.PledgeID, 0)
	equal(t, transaction.Amount, 25.0)
	equal(t, transaction.Fee, 0.76)
	equal(t, transaction.Donated, 15.0)
	equal(t, transaction.Payout, 0.0)
	equal(t, transaction.PayoutID, 88)
	equal(t, transaction.CheckNumber, "1001")
	equal(t, read[Contact](t, `{"id":9007199254740993}`).ID, 9007199254740993)
	equal(t, read[Contact](t, `{"id":"9007199254740993"}`).ID, 9007199254740993)
}

func TestOnlyPlainNumbersAreRead(t *testing.T) {
	for _, body := range []string{`{"amount":"NaN"}`, `{"amount":"Infinity"}`, `{"amount":"-inf"}`, `{"amount":"0x1p4"}`, `{"amount":"1_000"}`, `{"amount":"25 USD"}`} {
		if err := decodeRecord([]byte(body), new(Transaction)); err == nil {
			t.Errorf("%s was read as a number", body)
		}
	}
	equal(t, read[Transaction](t, `{"amount":"-1.5e2","contact_id":"1e3"}`).Amount, -150.0)
	equal(t, read[Transaction](t, `{"contact_id":"1e3"}`).ContactID, 1000)
}

func TestNestedObjectsBecomeRecords(t *testing.T) {
	contact := read[Contact](t, `{"emails":[{"type":"work","value":"p@example.com"},"junk"],
		"addresses":[{"id":3,"address_1":"12 Main St","is_primary":true}],
		"point_of_contact":{"first_name":"Sam"},"primary_address":null,
		"external_ids":[{"id":1,"label":"Shelterluv","external_id":"SISK-P-9"}],
		"custom_fields":[{"id":2,"field_id":5,"title":"Adopted","value":["Rex","Fido"]}]}`)

	equal(t, contact.Emails, []ContactPoint{{Type: "work", Value: "p@example.com"}})
	equal(t, contact.Addresses[0].Address1, "12 Main St")
	equal(t, contact.Addresses[0].ID, 3)
	equal(t, contact.Addresses[0].IsPrimary, true)
	equal(t, contact.PointOfContact.FirstName, "Sam")
	equal(t, contact.PrimaryAddress, nil)
	equal(t, contact.ExternalIDs[0].ExternalID, "SISK-P-9")
	equal(t, contact.CustomFields[0].Value, any([]any{"Rex", "Fido"}))
	equal(t, len(contact.Phones), 0)
}

func TestTagsAreReadFromAListAStringOrObjects(t *testing.T) {
	equal(t, read[Contact](t, `{"tags":["Foster","Donor"]}`).Tags, []string{"Foster", "Donor"})
	equal(t, read[Contact](t, `{"tags":"Foster, Donor"}`).Tags, []string{"Foster", "Donor"})
	equal(t, read[Contact](t, `{"tags":[{"name":"Foster"},{"name":""},{"id":3}]}`).Tags, []string{"Foster"})
	equal(t, read[Contact](t, `{"tags":{"0":"Foster","2":"Donor"}}`).Tags, []string{"Foster", "Donor"})
	equal(t, len(read[Contact](t, `{"tags":[]}`).Tags), 0)
	equal(t, len(read[Contact](t, `{}`).Tags), 0)

	tagged := read[Contact](t, `{"tags":["Foster"]}`)
	equal(t, tagged.HasTag("foster"), true)
	equal(t, tagged.HasTag("Donor"), false)
}

func TestContactTypeAndStats(t *testing.T) {
	company := read[Contact](t, `{"type":"company","stats":{"total_contributions":10,"recurring_contributions":"2.50"}}`)

	equal(t, company.IsCompany(), true)
	equal(t, company.IsIndividual(), false)
	equal(t, company.Stats, ContactStats{TotalContributions: 10, RecurringContributions: 2.5})
	equal(t, read[Contact](t, `{}`).IsIndividual(), true)
	equal(t, read[Contact](t, `{}`).Stats.RecurringContributions, 0.0)
}

func TestCampaignSettingsAndTransactionsNest(t *testing.T) {
	campaign := read[Campaign](t, `{"settings":[{"name":"theme_color","value":"#ff0000"},{"name":"hide_fund","value":false}],
		"cover":{"source":"upload","type":"image","url":"https://example.test/c.jpg"},
		"event":{"title":"Gala","start_at":"2024-06-01T18:00:00Z","private":false,"livestream":null}}`)
	transaction := read[Transaction](t, `{"method":"cash","transactions":[{"id":"5","amount":5,"captured":true,
			"line_items":[{"type":"donation","quantity":1,"price":5,"total":5}]}],
		"dedication":{"type":"in_memory_of","name":"Rex","recipient":{"name":"Pat","email":null}},
		"external_id":{"id":4,"label":"Shelterluv","external_id":"SISK-T-1"},
		"address":{"address_1":"12 Main St","zipcode":96097},"utm_parameters":{"referer":"https://example.test"}}`)

	color, found := campaign.Setting("theme_color")
	equal(t, color, any("#ff0000"))
	equal(t, found, true)
	hidden, found := campaign.Setting("hide_fund")
	equal(t, hidden, any(false))
	equal(t, found, true)
	_, found = campaign.Setting("missing")
	equal(t, found, false)
	equal(t, campaign.Cover.URL, "https://example.test/c.jpg")
	equal(t, campaign.Event.StartAt, time.Date(2024, 6, 1, 18, 0, 0, 0, time.UTC))
	equal(t, campaign.Event.Livestream, "")

	equal(t, transaction.Method, MethodCash)
	equal(t, transaction.Transactions[0].ID, "5")
	equal(t, transaction.Transactions[0].Captured, true)
	equal(t, transaction.Transactions[0].LineItems[0].Total, 5.0)
	equal(t, transaction.Dedication.Type, DedicationTypeInMemoryOf)
	equal(t, transaction.Dedication.Recipient, DedicationRecipient{Name: "Pat"})
	equal(t, transaction.ExternalID.ExternalID, "SISK-T-1")
	equal(t, transaction.Address.Zipcode, "96097")
	equal(t, transaction.UTMParameters["referer"], any("https://example.test"))
}

func TestAnEmptyListWhereAnObjectBelongsIsNothing(t *testing.T) {
	transaction := read[Transaction](t, `{"attribution_data":[],"utm_parameters":[],"address":[],"dedication":[],"giving_space":null}`)
	contact := read[Contact](t, `{"stats":[],"primary_address":[]}`)

	equal(t, len(transaction.AttributionData), 0)
	equal(t, len(transaction.UTMParameters), 0)
	equal(t, transaction.Address, nil)
	equal(t, transaction.Dedication, nil)
	equal(t, transaction.GivingSpace, nil)
	equal(t, contact.Stats, ContactStats{})
	equal(t, contact.PrimaryAddress, nil)
}

func TestAListWrittenAsAnObjectIsReadInOrder(t *testing.T) {
	contact := read[Contact](t, `{"emails":{"2":{"value":"b@example.com"},"0":{"value":"a@example.com"}}}`)

	equal(t, contact.Emails, []ContactPoint{{Value: "b@example.com"}, {Value: "a@example.com"}})
}

func TestAValueOfTheWrongKindIsAnErrorThatNamesTheFieldAndNotTheValue(t *testing.T) {
	for body, want := range map[string]string{
		`{"amount":{"value":"s3cret"}}`:                        "field amount: cannot read an object as a number",
		`{"contact_id":"s3cret"}`:                              "field contact_id: cannot read a string as a whole number",
		`{"contact_id":1.5}`:                                   "field contact_id: cannot read a number as a whole number",
		`{"created_at":"s3cret"}`:                              "field created_at: cannot read a string as a time",
		`{"created_at":1704164645}`:                            "field created_at: cannot read a number as a time",
		`{"captured":"s3cret"}`:                                "field captured: cannot read a string as true or false",
		`{"email":["s3cret"]}`:                                 "field email: cannot read a list as a string",
		`{"line_items":"s3cret"}`:                              "field line_items: cannot read a string as a list",
		`{"dedication":"s3cret"}`:                              "field dedication: cannot read a string as an object",
		`{"transactions":[{"line_items":[{},{"total":[5]}]}]}`: "field transactions[0].line_items[1].total: cannot read a list as a number",
		`"s3cret"`: "cannot read a string as an object",
	} {
		err := decodeRecord([]byte(body), new(Transaction))
		if err == nil || err.Error() != want {
			t.Errorf("%s: got %v, want %s", body, err, want)
		}
		if err != nil && strings.Contains(err.Error(), "s3cret") {
			t.Errorf("the value is in the error %q", err)
		}
	}
}

func TestARecordIsReadTheSameWayByEncodingJSON(t *testing.T) {
	var delivery struct {
		Event string      `json:"event"`
		Data  Transaction `json:"data"`
	}
	body := `{"event":"transaction.succeeded","data":{"id":"t1","amount":"25.00","is_offline":"1","transacted_at":"2024-06-01 18:00:00"}}`
	if err := json.Unmarshal([]byte(body), &delivery); err != nil {
		t.Fatal(err)
	}

	equal(t, delivery.Event, EventTransactionSucceeded)
	equal(t, delivery.Data.Amount, 25.0)
	equal(t, delivery.Data.IsOffline, true)
	equal(t, delivery.Data.TransactedAt, time.Date(2024, 6, 1, 18, 0, 0, 0, time.UTC))
	sameJSON(t, string(delivery.Data.Raw), `{"id":"t1","amount":"25.00","is_offline":"1","transacted_at":"2024-06-01 18:00:00"}`)
}

func TestReadingIntoARecordLeavesNothingOfWhatItHeld(t *testing.T) {
	fund := Fund{ID: "F1", Name: "General", Raised: 5}
	body := []byte(`{"id":"F2"}`)
	if err := json.Unmarshal(body, &fund); err != nil {
		t.Fatal(err)
	}
	copy(body, `{"id":"XX"}`)

	equal(t, fund.ID, "F2")
	equal(t, fund.Name, "")
	equal(t, fund.Raised, 0.0)
	equal(t, string(fund.Raw), `{"id":"F2"}`)
}

func TestARecordWrittenAsJSONReadsBackTheSame(t *testing.T) {
	first := read[Contact](t, `{"id":7,"first_name":"Pat","tags":["Foster"],"is_email_subscribed":true,
		"created_at":"2024-01-02T03:04:05Z","emails":[{"type":"work","value":"p@example.com"}],
		"primary_address":{"id":3,"city":"Yreka"},"stats":{"total_contributions":10}}`)
	written, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(written), "0001-01-01") {
		t.Errorf("a time that is not set was written: %s", written)
	}
	second := read[Contact](t, string(written))

	first.Raw, second.Raw = nil, nil
	equal(t, second, first)
}

func TestATicketKnowsWhetherItWasCheckedIn(t *testing.T) {
	equal(t, read[Ticket](t, `{"checked_in_at":"2024-06-01T18:00:00Z"}`).IsCheckedIn(), true)
	equal(t, read[Ticket](t, `{"checked_in_at":null}`).IsCheckedIn(), false)
}

func TestTheListsOfNamedValuesHoldTheirConstants(t *testing.T) {
	equal(t, len(PaymentMethods), 15)
	equal(t, len(WebhookEvents), 12)
	equal(t, CampaignTypes, []string{"general", "collect", "fundraise", "event"})
	equal(t, ContactTypes, []string{"individual", "company"})
	equal(t, DiscountCodeTypes, []string{"percentage", "fixed"})
	equal(t, DedicationTypes, []string{"in_memory_of", "in_honor_of"})
	equal(t, len(ContactActivityTypes), 7)
}
