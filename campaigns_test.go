package givebutter

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestCampaignsAreListedCreatedFoundUpdatedAndDeleted(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/campaigns", ok(envelope(`[{"id":1,"code":"ABC"}]`, 1, false)))
	a.on("POST /v1/campaigns", ok(`{"id":2}`))
	a.on("GET /v1/campaigns/2", ok(`{"id":2}`))
	a.on("PUT /v1/campaigns/2", ok(`{"id":2,"title":"New"}`))
	a.on("DELETE /v1/campaigns/2", ok(""))
	campaigns := a.client.Campaigns
	ctx := t.Context()
	listed := true

	equal(t, must(campaigns.List(ctx, &CampaignListOptions{Public: &listed}))(t).Data[0].Code, "ABC")
	equal(t, a.last().query, url.Values{"public": {"true"}})

	equal(t, must(campaigns.Create(ctx, CampaignParams{
		Type: CampaignTypeGeneral, Title: "Spring", Goal: 5000, EndAt: time.Date(2027, 6, 1, 7, 0, 0, 0, time.UTC),
		Settings: []CampaignSettingParams{{Name: "hide_money_raised", Value: true}},
	}))(t).ID, 2)
	sameJSON(t, a.last().body, `{"type":"general","title":"Spring","goal":5000,"end_at":"2027-06-01T07:00:00Z",
		"settings":[{"name":"hide_money_raised","value":true}]}`)

	equal(t, must(campaigns.Find(ctx, 2))(t).ID, 2)

	equal(t, must(campaigns.Update(ctx, 2, CampaignParams{
		Title: "New", Public: new(bool), Cover: &CampaignCoverParams{Source: "upload", Type: "image", URL: "https://example.test/c.jpg"},
	}))(t).Title, "New")
	sameJSON(t, a.last().body, `{"title":"New","public":false,"cover":{"source":"upload","type":"image","url":"https://example.test/c.jpg"}}`)

	if err := campaigns.Delete(ctx, 2); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/campaigns/2")
}

func TestCampaignMembersAndTeamsAreReadAndRemoved(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/campaigns/2/members", ok(envelope(`[{"id":5,"raised":12.5}]`, 1, false)))
	a.on("GET /v1/campaigns/2/members/5", ok(`{"id":5}`))
	a.on("DELETE /v1/campaigns/2/members/5", ok(`{}`))
	a.on("GET /v1/campaigns/2/teams", ok(envelope(`[{"id":6,"members":3}]`, 1, false)))
	a.on("GET /v1/campaigns/2/teams/6", ok(`{"id":6}`))
	a.on("DELETE /v1/campaigns/2/teams/6", ok(""))
	members, teams := a.client.Campaigns.Members(2), a.client.Campaigns.Teams(2)
	ctx := t.Context()

	equal(t, must(members.List(ctx, nil))(t).Data[0].Raised, 12.5)
	equal(t, collect(t, members.All(ctx, nil))[0].ID, 5)
	equal(t, must(members.Find(ctx, 5))(t).ID, 5)
	if err := members.Delete(ctx, 5); err != nil {
		t.Fatal(err)
	}

	equal(t, must(teams.List(ctx, nil))(t).Data[0].Members, 3)
	equal(t, collect(t, teams.All(ctx, nil))[0].ID, 6)
	equal(t, must(teams.Find(ctx, 6))(t).ID, 6)
	if err := teams.Delete(ctx, 6); err != nil {
		t.Fatal(err)
	}
	equal(t, a.count("DELETE", "/v1/campaigns/2/members/5")+a.count("DELETE", "/v1/campaigns/2/teams/6"), 2)
}

func TestCampaignTicketTypesAreListedCreatedAndFound(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/campaigns/2/items/tickets", ok(envelope(`[{"id":7,"active":true,"pictures":[{"url":"https://example.test/p.jpg"}]}]`, 1, false)))
	a.on("POST /v1/campaigns/2/items/tickets", ok(`{"id":8}`))
	a.on("GET /v1/campaigns/2/items/tickets/8", ok(`{"id":8,"price":"25.00"}`))
	tickets := a.client.Campaigns.Tickets(2)
	ctx := t.Context()
	price, free := 25.0, 0.0

	listed := must(tickets.List(ctx, nil))(t)
	equal(t, listed.Data[0].Active, true)
	equal(t, string(listed.Data[0].Pictures), `[{"url":"https://example.test/p.jpg"}]`)
	equal(t, collect(t, tickets.All(ctx, nil))[0].ID, 7)

	equal(t, must(tickets.Create(ctx, CampaignTicketParams{Name: "GA", Price: &price, TotalQuantity: 100}))(t).ID, 8)
	sameJSON(t, a.last().body, `{"name":"GA","price":25,"total_quantity":100}`)
	must(tickets.Create(ctx, CampaignTicketParams{Name: "Child", Price: &free}))(t)
	sameJSON(t, a.last().body, `{"name":"Child","price":0}`)

	equal(t, must(tickets.Find(ctx, 8))(t).Price, 25.0)
}

func TestDiscountCodes(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/campaigns/2/discount-codes", ok(envelope(`[{"id":1,"code":"HALF","active":"1","uses":null}]`, 1, false)))
	a.on("POST /v1/campaigns/2/discount-codes", ok(`{"id":3}`))
	a.on("GET /v1/campaigns/2/discount-codes/3", ok(`{"id":3}`))
	a.on("PUT /v1/campaigns/2/discount-codes/3", ok(`{"id":3}`))
	a.on("DELETE /v1/campaigns/2/discount-codes/3", status(204, ""))
	codes := a.client.Campaigns.DiscountCodes(2)
	ctx := t.Context()
	active := true

	listed := must(codes.List(ctx, nil))(t)
	equal(t, listed.Data[0].Code, "HALF")
	equal(t, listed.Data[0].Active, true)
	equal(t, collect(t, codes.All(ctx, nil))[0].ID, 1)

	equal(t, must(codes.Create(ctx, DiscountCodeParams{Code: "HALF", Type: DiscountTypePercentage, Amount: 50, Active: &active}))(t).ID, 3)
	sameJSON(t, a.last().body, `{"code":"HALF","type":"percentage","amount":50,"active":true}`)
	equal(t, must(codes.Find(ctx, 3))(t).ID, 3)
	equal(t, must(codes.Update(ctx, 3, DiscountCodeParams{Amount: 40, Active: new(bool)}))(t).ID, 3)
	sameJSON(t, a.last().body, `{"amount":40,"active":false}`)
	if err := codes.Delete(ctx, 3); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method+" "+a.last().path, "DELETE /v1/campaigns/2/discount-codes/3")
}

func TestACampaignThatRaisedMoneyCanNotBeDeleted(t *testing.T) {
	a := newAPI(t)
	a.on("DELETE /v1/campaigns/2", status(409, `{"error":{"message":"This campaign has already raised money, and can not be deleted."}}`))

	err := a.client.Campaigns.Delete(t.Context(), 2)

	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("got %v, want a ConflictError", err)
	}
	if !strings.Contains(err.Error(), "already raised money") {
		t.Errorf("the message is missing from %q", err)
	}
}
