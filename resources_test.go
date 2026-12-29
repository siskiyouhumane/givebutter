package givebutter

import (
	"errors"
	"net/url"
	"slices"
	"testing"
)

func TestFundsAreListedCreatedUpdatedAndDeleted(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/funds", ok(envelope(`[{"id":"F1","raised":10.5,"supporters":3}]`, 1, false)))
	a.on("POST /v1/funds", ok(`{"id":"F2"}`))
	a.on("PUT /v1/funds/F2", ok(`{"id":"F2","name":"Vet"}`))
	a.on("DELETE /v1/funds/F2", ok(""))
	ctx := t.Context()

	listed := must(a.client.Funds.List(ctx, nil))(t)
	equal(t, fundIDs(listed.Data), []any{"F1"})
	equal(t, listed.Data[0].Raised, 10.5)
	equal(t, listed.Data[0].Supporters, 3)

	equal(t, must(a.client.Funds.Create(ctx, FundParams{Name: "Vet care", Code: "VET"}))(t).ID, "F2")
	sameJSON(t, a.last().body, `{"name":"Vet care","code":"VET"}`)
	equal(t, must(a.client.Funds.Update(ctx, "F2", FundParams{Name: "Vet"}))(t).Name, "Vet")
	sameJSON(t, a.last().body, `{"name":"Vet"}`)
	if err := a.client.Funds.Delete(ctx, "F2"); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/funds/F2")
}

func TestHouseholdsAreListedInAnEnvelopeAndWalked(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/households", ok(envelope(`[{"id":1,"account_id":7,"contacts":[{"id":42,"name_display":"Pat Adopter"}]},{"id":2}]`, 1, true)))
	a.on("GET /v1/households?page=2", ok(envelope(`[{"id":3}]`, 2, false)))
	ctx := t.Context()

	page := must(a.client.Households.List(ctx, &HouseholdListOptions{HeadContactID: 9, Contacts: []int64{42, 43}, Query: "Adopter"}))(t)
	equal(t, page.Total, 4)
	equal(t, page.HasNext(), true)
	equal(t, page.Data[0].AccountID, "7")
	equal(t, page.Data[0].Contacts[0].ID, 42)
	equal(t, a.last().query, url.Values{"headContactId": {"9"}, "contacts": {"42,43"}, "query": {"Adopter"}})

	found := collect(t, a.client.Households.All(ctx, nil))
	equal(t, ids(found, func(h *Household) any { return h.ID }), []any{int64(1), int64(2), int64(3)})
	equal(t, a.last().query, url.Values{"page": {"2"}, "per_page": {"100"}})
}

func TestHouseholdsAreCreatedFoundUpdatedAndDeleted(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/households", ok(`{"id":4,"name":"Adopters"}`))
	a.on("GET /v1/households/4", ok(`{"id":4,"contacts":[{"id":42,"first_name":"Pat"}]}`))
	a.on("PUT /v1/households/4", ok(`{"id":4}`))
	a.on("DELETE /v1/households/4", status(204, ""))
	ctx := t.Context()

	equal(t, must(a.client.Households.Create(ctx, HouseholdParams{Name: "Adopters", HeadContactID: 42}))(t).Name, "Adopters")
	sameJSON(t, a.last().body, `{"name":"Adopters","head_contact_id":42}`)
	equal(t, must(a.client.Households.Find(ctx, 4))(t).Contacts[0].FirstName, "Pat")
	equal(t, must(a.client.Households.Update(ctx, 4, HouseholdParams{Note: "x"}))(t).ID, 4)
	sameJSON(t, a.last().body, `{"note":"x"}`)
	if err := a.client.Households.Delete(ctx, 4); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/households/4")
}

func TestHouseholdContactsAreListedAddedAndRemoved(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/households/4/contacts", ok(envelope(`[{"id":42}]`, 1, false)))
	a.on("POST /v1/households/4/contacts", ok(`{"id":4,"contacts":[{"id":42}]}`))
	a.on("GET /v1/households/4/contacts/42", ok(`{"id":42}`))
	a.on("DELETE /v1/households/4/contacts/42", ok(`{"id":4,"contacts":[]}`))
	contacts := a.client.Households.Contacts(4)
	ctx := t.Context()

	equal(t, contactIDs(must(contacts.List(ctx, nil))(t).Data), []any{int64(42)})
	equal(t, contactIDs(collect(t, contacts.All(ctx, nil))), []any{int64(42)})

	added := must(contacts.Add(ctx, 42))(t)
	equal(t, added.ID, 4)
	equal(t, len(added.Contacts), 1)
	sameJSON(t, a.last().body, `{"contact_id":42}`)

	equal(t, must(contacts.Find(ctx, 42))(t).ID, 42)

	removed := must(contacts.Remove(ctx, 42))(t)
	equal(t, removed.ID, 4)
	equal(t, len(removed.Contacts), 0)
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/households/4/contacts/42")
}

func TestTheListsThatOnlyRead(t *testing.T) {
	a := newAPI(t)
	for _, name := range []string{"messages", "pledges"} {
		a.on("GET /v1/"+name, ok(envelope(`[{"id":7}]`, 1, false)))
		a.on("GET /v1/"+name+"/7", ok(`{"id":7}`))
	}
	for _, name := range []string{"payouts", "plans", "tickets"} {
		a.on("GET /v1/"+name, ok(envelope(`[{"id":"a"}]`, 1, false)))
		a.on("GET /v1/"+name+"/a", ok(`{"id":"a"}`))
	}
	c, ctx := a.client, t.Context()

	equal(t, must(c.Messages.List(ctx, nil))(t).Data[0].ID, 7)
	equal(t, collect(t, c.Messages.All(ctx, nil))[0].ID, 7)
	equal(t, must(c.Messages.Find(ctx, 7))(t).ID, 7)

	equal(t, must(c.Pledges.List(ctx, nil))(t).Data[0].ID, 7)
	equal(t, collect(t, c.Pledges.All(ctx, nil))[0].ID, 7)
	equal(t, must(c.Pledges.Find(ctx, 7))(t).ID, 7)

	equal(t, must(c.Payouts.List(ctx, nil))(t).Data[0].ID, "a")
	equal(t, collect(t, c.Payouts.All(ctx, nil))[0].ID, "a")
	equal(t, must(c.Payouts.Find(ctx, "a"))(t).ID, "a")

	equal(t, must(c.Plans.List(ctx, nil))(t).Data[0].ID, "a")
	equal(t, collect(t, c.Plans.All(ctx, nil))[0].ID, "a")
	equal(t, must(c.Plans.Find(ctx, "a"))(t).ID, "a")

	equal(t, must(c.Tickets.List(ctx, nil))(t).Data[0].ID, "a")
	equal(t, collect(t, c.Tickets.All(ctx, nil))[0].ID, "a")
	equal(t, must(c.Tickets.Find(ctx, "a"))(t).ID, "a")

	equal(t, len(a.sent()), 15)
	for _, sent := range a.sent() {
		equal(t, sent.method, "GET")
	}
}

func TestAPlanIsReadAsGivebutterWritesOne(t *testing.T) {
	plan := read[Plan](t, `{"id":"p1","contact_id":42,"amount":25,"fee_covered":"0.76","frequency":"monthly",
		"next_bill_date":"2027-01-15 08:00:00","start_at":"2026-01-15 08:00:00","canceled_at":null}`)

	equal(t, plan.FeeCovered, 0.76)
	equal(t, plan.Amount, 25.0)
	equal(t, plan.NextBillDate.Format("2006-01-02T15:04:05Z07:00"), "2027-01-15T08:00:00Z")
	equal(t, plan.CanceledAt.IsZero(), true)
}

func TestAPlanCanBeFoundWithTheDonorsDetailsAndPlansFilteredByContact(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/plans/p1", ok(`{"id":"p1"}`))
	a.on("GET /v1/plans", ok(envelope(`[]`, 1, false)))
	ctx := t.Context()

	equal(t, must(a.client.Plans.FindWith(ctx, "p1", &PlanFindOptions{Email: "pat@example.com"}))(t).ID, "p1")
	equal(t, a.last().query, url.Values{"email": {"pat@example.com"}})

	equal(t, len(must(a.client.Plans.List(ctx, &PlanListOptions{Contacts: []int64{42}}))(t).Data), 0)
	equal(t, a.last().query, url.Values{"contacts": {"42"}})
}

func TestWebhooksAreListedCreatedFoundUpdatedAndDeleted(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/webhooks", ok(envelope(`[{"id":"w1","events":["contact.created"]}]`, 1, false)))
	a.on("POST /v1/webhooks", ok(`{"id":"w2","enabled":true}`))
	a.on("GET /v1/webhooks/w2", ok(`{"id":"w2"}`))
	a.on("PUT /v1/webhooks/w2", ok(`{"id":"w2"}`))
	a.on("DELETE /v1/webhooks/w2", ok(""))
	hook := WebhookParams{URL: "https://example.test/hook", Events: []string{EventContactCreated}}
	ctx := t.Context()

	equal(t, must(a.client.Webhooks.List(ctx, nil))(t).Data[0].Events, []string{"contact.created"})
	equal(t, must(a.client.Webhooks.Create(ctx, hook))(t).Enabled, true)
	sameJSON(t, a.last().body, `{"url":"https://example.test/hook","events":["contact.created"]}`)
	equal(t, must(a.client.Webhooks.Find(ctx, "w2"))(t).ID, "w2")

	hook.Enabled = new(bool)
	equal(t, must(a.client.Webhooks.Update(ctx, "w2", hook))(t).ID, "w2")
	sameJSON(t, a.last().body, `{"url":"https://example.test/hook","events":["contact.created"],"enabled":false}`)
	if err := a.client.Webhooks.Delete(ctx, "w2"); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/webhooks/w2")
}

func TestWebhookActivitiesAreRead(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/webhooks/w2/activities", ok(envelope(`[{"id":"a1","event":"contact.created","status":200,"payload":{"id":42}}]`, 1, false)))
	a.on("GET /v1/webhooks/w2/activities/a1", ok(`{"id":"a1"}`))
	activities := a.client.Webhooks.Activities("w2")
	ctx := t.Context()

	listed := must(activities.List(ctx, nil))(t)
	equal(t, listed.Data[0].Event, EventContactCreated)
	equal(t, listed.Data[0].Status, "200")
	equal(t, string(listed.Data[0].Payload), `{"id":42}`)
	equal(t, collect(t, activities.All(ctx, nil))[0].ID, "a1")
	equal(t, must(activities.Find(ctx, "a1"))(t).ID, "a1")
	equal(t, slices.Contains(WebhookEvents, EventTransactionSucceeded), true)
}

func TestSSOEndpointsLiveUnderTheirOwnPrefix(t *testing.T) {
	a := newAPI(t)
	a.on("GET /sso/v1/account", ok(`{"id":"acct","name":"Shelter","last_campaign_id":3}`))
	a.on("GET /sso/v1/campaigns/3", ok(`{"id":3}`))
	ctx := t.Context()

	account := must(a.client.SSO.Account(ctx))(t)
	equal(t, account.Name, "Shelter")
	equal(t, account.LastCampaignID, 3)
	equal(t, must(a.client.SSO.Campaign(ctx, 3))(t).ID, 3)
	equal(t, a.last().path, "/sso/v1/campaigns/3")
}

func TestAnAPIKeyIsTurnedAwayFromTheSSOEndpoints(t *testing.T) {
	a := newAPI(t)
	a.on("GET /sso/v1/account", status(401, `{"message":"Unauthenticated."}`))

	_, err := a.client.SSO.Account(t.Context())

	var rejected *AuthenticationError
	if !errors.As(err, &rejected) {
		t.Fatalf("got %v, want an AuthenticationError", err)
	}
}

func TestRawRequestsAreThereForAnythingElse(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/new-thing", ok(`{"x":1}`))
	a.on("POST /v1/new-thing", ok(`{"data":{"id":"F9","raised":"5.50"}}`))
	ctx := t.Context()

	var got map[string]any
	if err := a.client.Get(ctx, "v1/new-thing", url.Values{"a": {"1"}}, &got); err != nil {
		t.Fatal(err)
	}
	equal(t, got, map[string]any{"x": 1.0})
	equal(t, a.last().query, url.Values{"a": {"1"}})

	var wrapped struct {
		Data Fund `json:"data"`
	}
	if err := a.client.Post(ctx, "v1/new-thing", map[string]any{"y": 1}, &wrapped); err != nil {
		t.Fatal(err)
	}
	equal(t, wrapped.Data.Raised, 5.5)
	equal(t, a.last().body, `{"y":1}`)
}
