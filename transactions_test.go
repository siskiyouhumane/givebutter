package givebutter

import (
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestTransactionsAreListedWithFiltersCreatedAndUpdated(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/transactions", ok(envelope(`[{"id":"t1","internal_note":"x"}]`, 1, false)))
	a.on("POST /v1/transactions", ok(`{"data":{"id":"t2","is_offline":false,"external_id":{"id":4,"label":"Mightycause","external_id":"1"}}}`))
	a.on("PUT /v1/transactions/t2", ok(`{"id":"t2"}`))
	ctx := t.Context()

	listed := must(a.client.Transactions.List(ctx, &TransactionListOptions{
		TransactedAfter: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Scope: "all", Contacts: []int64{1, 2},
	}))(t)
	equal(t, listed.Data[0].ID, "t1")
	equal(t, listed.Data[0].InternalNote, "x")
	equal(t, a.last().query, url.Values{"transactedAfter": {"2024-01-01T00:00:00Z"}, "scope": {"all"}, "contacts": {"1,2"}})

	at := time.Date(2026, 12, 1, 20, 0, 37, 0, time.FixedZone("PST", -8*60*60))
	created := must(a.client.Transactions.Create(ctx, TransactionCreateParams{
		ContactID: 42, CampaignCode: "YBLI3G", Amount: 25, Method: MethodCard, TransactedAt: at,
		ExternalID: "1", ExternalLabel: "Mightycause", InternalNote: "Mightycause #1",
	}))(t)
	equal(t, created.ID, "t2")
	equal(t, created.ExternalID.Label, "Mightycause")
	sameJSON(t, a.last().body, `{"contact_id":42,"campaign_code":"YBLI3G","amount":25,"method":"card",
		"transacted_at":"2026-12-02T04:00:37Z","external_id":"1","external_label":"Mightycause","internal_note":"Mightycause #1"}`)

	updated := must(a.client.Transactions.Update(ctx, "t2", TransactionUpdateParams{
		InternalNote: "edited", Dedication: &DedicationParams{Type: DedicationTypeInHonorOf, Name: "Rex"},
	}))(t)
	equal(t, updated.ID, "t2")
	sameJSON(t, a.last().body, `{"internal_note":"edited","dedication":{"type":"in_honor_of","name":"Rex"}}`)
}

func TestAnAmountInCentsIsWrittenExactly(t *testing.T) {
	for cents, want := range map[int]string{1234: `{"amount":12.34}`, 10: `{"amount":0.1}`, 94803311: `{"amount":948033.11}`, 2500: `{"amount":25}`} {
		body := must(encodeBody(TransactionCreateParams{Amount: float64(cents) / 100}, nil))(t)
		equal(t, string(body), want)
	}
}

func TestATransactionMadeThroughTheAPICanNotBeUpdated(t *testing.T) {
	a := newAPI(t)
	a.on("PUT /v1/transactions/t2", status(422, `{"message":"Only offline transactions can be updated via the public API"}`))

	_, err := a.client.Transactions.Update(t.Context(), "t2", TransactionUpdateParams{InternalNote: "edited"})

	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("got %v, want a ValidationError", err)
	}
	equal(t, invalid.Message, "Only offline transactions can be updated via the public API")
	equal(t, len(invalid.Fields), 0)
}
