package givebutter

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestListFiltersAreWrittenAsTheAPISpellsThem(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts", ok(envelope(`[]`, 1, false)))

	must(a.client.Contacts.List(t.Context(), &ContactListOptions{
		CreatedAfter: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), SortBy: "created_at", Type: ContactTypeCompany,
		Tags: []string{"Foster", "Donor"}, Email: []string{"a@example.com", "b@example.com"},
	}))(t)

	equal(t, a.last().query, url.Values{
		"createdAfter": {"2024-01-02T00:00:00Z"}, "sortBy": {"created_at"}, "type": {"company"},
		"tags": {"Foster,Donor"}, "email": {"a@example.com,b@example.com"},
	})
}

func TestFindReadsOneRecordWithOrWithoutADataEnvelope(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts/42", ok(`{"data":{"id":42}}`))
	a.on("GET /v1/funds/F1", ok(`{"id":"F1","name":"General"}`))

	equal(t, must(a.client.Contacts.Find(t.Context(), 42))(t).ID, 42)
	equal(t, must(a.client.Funds.Find(t.Context(), "F1"))(t).Name, "General")
}

func TestIDsAreMadeSafeForThePath(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/transactions/a%20b%3F", ok(`{"id":"a b?"}`))

	equal(t, must(a.client.Transactions.Find(t.Context(), "a b?"))(t).ID, "a b?")
	equal(t, a.last().path, "/v1/transactions/a%20b%3F")
}

func TestAMissingRecordIsANotFoundError(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts/9", status(404, `{"message":"No query results"}`))

	_, err := a.client.Contacts.Find(t.Context(), 9)

	var missing *NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("got %v, want a NotFoundError", err)
	}
	equal(t, err.Error(), "givebutter: GET v1/contacts/9: HTTP 404: No query results")
}

func TestASuccessWithNoRecordInItIsAnErrorForARead(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts/1", ok(""))
	a.on("GET /v1/contacts/2", ok(`{"data":null}`))
	a.on("GET /v1/contacts/3", ok(`null`))
	a.on("GET /v1/contacts/4", ok(`<html>Maintenance</html>`))
	a.on("GET /v1/contacts/5", ok(`not json`))

	for id, want := range map[int64]string{
		1: "the answer holds no record", 2: "the answer holds no record", 3: "the answer holds no record",
		4: "the answer is not JSON", 5: "the answer is not JSON",
	} {
		contact, err := a.client.Contacts.Find(t.Context(), id)
		if contact != nil || err == nil || !strings.HasSuffix(err.Error(), want) {
			t.Errorf("contact %d: got %v, %v", id, contact, err)
		}
	}
}

func TestAWriteAnsweredWithNothingGivesAnEmptyRecord(t *testing.T) {
	a := newAPI(t)
	a.on("PUT /v1/contacts/1", status(204, ""))

	contact := must(a.client.Contacts.Update(t.Context(), 1, ContactUpdateParams{FirstName: "Sam"}))(t)

	equal(t, contact.ID, 0)
	equal(t, len(contact.Raw), 0)
}

func TestARecordThatCanNotBeReadSaysWhichRequestAndField(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts/9", ok(`{"id":9,"emails":[{"value":{"private":"x"}}]}`))

	_, err := a.client.Contacts.Find(t.Context(), 9)

	if err == nil || err.Error() != "givebutter: GET v1/contacts/9: field emails[0].value: cannot read an object as a string" {
		t.Errorf("got %v", err)
	}
}

func TestContactsAreCreatedUpdatedArchivedAndRestored(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/contacts", ok(`{"id":77}`))
	a.on("PUT /v1/contacts/77", ok(`{"id":77,"first_name":"Sam"}`))
	a.on("DELETE /v1/contacts/77", ok(""))
	a.on("PATCH /v1/contacts/77/restore", ok(`{"data":{"id":77}}`))
	ctx := t.Context()

	created := must(a.client.Contacts.Create(ctx, ContactCreateParams{
		FirstName: "Pat", LastName: "Adopter", PrimaryEmail: "pat@example.com", Tags: []string{"Foster"},
		Emails: []ContactEmailParams{{Value: "p@work.test", Type: "work"}}, EmailSubscription: new(true), ForceCreate: true,
	}))(t)
	equal(t, created.ID, 77)
	sameJSON(t, a.last().body, `{"first_name":"Pat","last_name":"Adopter","primary_email":"pat@example.com","tags":["Foster"],
		"emails":[{"value":"p@work.test","type":"work"}],"email_subscription":true,"force_create":true}`)
	equal(t, a.last().header.Get("Content-Type"), "application/json")

	updated := must(a.client.Contacts.Update(ctx, 77, ContactUpdateParams{
		FirstName: "Sam", LastName: "Adopter", Phones: []ContactPhoneParams{{Value: "+15305550100", IsPrimary: new(true)}},
		SMSOptIn: new(false), RemoveAddressIDs: []int64{3},
	}))(t)
	equal(t, updated.FirstName, "Sam")
	sameJSON(t, a.last().body, `{"first_name":"Sam","last_name":"Adopter","phones":[{"value":"+15305550100","is_primary":true}],
		"sms_opt_in":false,"remove_address_ids":[3]}`)

	if err := a.client.Contacts.Archive(ctx, 77); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method, "DELETE")
	equal(t, a.last().body, "")

	equal(t, must(a.client.Contacts.Restore(ctx, 77))(t).ID, 77)
	equal(t, a.last().method+" "+a.last().path, "PATCH /v1/contacts/77/restore")
	equal(t, a.last().body, "")
}

func TestTagsAreAddedRemovedAndSyncedThroughTheirOwnEndpoints(t *testing.T) {
	a := newAPI(t)
	for _, action := range []string{"add", "remove", "sync"} {
		a.on("POST /v1/contacts/42/tags/"+action, ok(`{"id":42,"tags":["Foster"]}`))
	}
	ctx := t.Context()

	equal(t, must(a.client.Contacts.AddTags(ctx, 42, "Foster", "Donor"))(t).Tags, []string{"Foster"})
	equal(t, a.last().path, "/v1/contacts/42/tags/add")
	sameJSON(t, a.last().body, `{"tags":["Foster","Donor"]}`)

	must(a.client.Contacts.RemoveTags(ctx, 42, "Donor"))(t)
	equal(t, a.last().path, "/v1/contacts/42/tags/remove")
	sameJSON(t, a.last().body, `{"tags":["Donor"]}`)

	must(a.client.Contacts.SyncTags(ctx, 42, []string{"Foster"}...))(t)
	equal(t, a.last().path, "/v1/contacts/42/tags/sync")
	sameJSON(t, a.last().body, `{"tags":["Foster"]}`)

	must(a.client.Contacts.SyncTags(ctx, 42))(t)
	sameJSON(t, a.last().body, `{"tags":[]}`)
}

func TestARejectedContactIsAValidationErrorWithGivebuttersMessage(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/contacts", status(422, `{"message":"The name is required.","errors":{"first_name":["req"]}}`))

	_, err := a.client.Contacts.Create(t.Context(), ContactCreateParams{PrimaryEmail: "x@example.com"})

	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("got %v, want a ValidationError", err)
	}
	equal(t, invalid.StatusCode, 422)
	equal(t, invalid.Fields["first_name"], []string{"req"})
	if !strings.Contains(err.Error(), "The name is required.") {
		t.Errorf("the message is missing from %q", err)
	}
}

func TestARecordWithItsOwnDataFieldIsNotMistakenForAnEnvelope(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/contacts/42/activities", ok(`{"id":9,"type":"note","data":{"note":"Called back"}}`))

	activity := must(a.client.Contacts.Activities(42).Create(t.Context(), ContactActivityParams{Type: ActivityTypeNote, Note: "Called back"}))(t)

	equal(t, activity.ID, 9)
	equal(t, activity.Data, map[string]any{"note": "Called back"})
}

func TestABlankIDIsRefusedAndNothingIsSent(t *testing.T) {
	a := newAPI(t)
	ctx := t.Context()

	_, find := a.client.Funds.Find(ctx, "")
	_, zero := a.client.Contacts.Find(ctx, 0)
	_, update := a.client.Contacts.Update(ctx, 0, ContactUpdateParams{FirstName: "Sam"})
	_, parent := a.client.Contacts.Activities(0).List(ctx, nil)
	_, add := a.client.Households.Contacts(4).Add(ctx, 0)
	var walked error
	for _, err := range a.client.Contacts.Activities(0).All(ctx, nil) {
		walked = err
	}
	for name, err := range map[string]error{
		"find": find, "zero": zero, "update": update, "parent": parent, "add": add, "walked": walked,
		"archive":  a.client.Contacts.Archive(ctx, -1),
		"delete":   a.client.Contacts.Activities(42).Delete(ctx, 0),
		"webhooks": a.client.Webhooks.Delete(ctx, " "),
	} {
		if !errors.Is(err, ErrBlankID) {
			t.Errorf("%s: got %v, want ErrBlankID", name, err)
		}
	}
	equal(t, len(a.sent()), 0)
}

func TestContactActivitiesAreScopedToTheirContact(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts/42/activities", ok(envelope(`[{"id":1,"type":"note"}]`, 1, false)))
	a.on("POST /v1/contacts/42/activities", ok(`{"id":2}`))
	a.on("GET /v1/contacts/42/activities/2", ok(`{"id":2,"created_by":{"id":5,"first_name":"Kim"},"resource_type":"transaction","resource":{"id":"t1"}}`))
	a.on("PUT /v1/contacts/42/activities/2", ok(`{"id":2}`))
	a.on("DELETE /v1/contacts/42/activities/2", status(204, ""))
	activities := a.client.Contacts.Activities(42)
	ctx := t.Context()

	listed := must(activities.List(ctx, &ContactActivityListOptions{Type: ActivityTypeNote}))(t)
	equal(t, listed.Data[0].Type, "note")
	equal(t, a.last().query, url.Values{"type": {"note"}})
	equal(t, len(collect(t, activities.All(ctx, nil))), 1)

	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	equal(t, must(activities.Create(ctx, ContactActivityParams{Type: ActivityTypeNote, Subject: "giveluv", Note: "Called back", OccurredAt: at}))(t).ID, 2)
	sameJSON(t, a.last().body, `{"type":"note","subject":"giveluv","note":"Called back","occurred_at":"2026-12-01T12:00:00Z"}`)

	found := must(activities.Find(ctx, 2))(t)
	equal(t, found.CreatedBy.FirstName, "Kim")
	equal(t, found.CreatedBy.ID, "5")
	equal(t, string(found.Resource), `{"id":"t1"}`)

	equal(t, must(activities.Update(ctx, 2, ContactActivityParams{Note: "Edited"}))(t).ID, 2)
	sameJSON(t, a.last().body, `{"note":"Edited"}`)

	if err := activities.Delete(ctx, 2); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/contacts/42/activities/2")
}
