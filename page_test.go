package givebutter

import (
	"context"
	"errors"
	"iter"
	"net/url"
	"testing"
)

func ids[T any](records []*T, id func(*T) any) []any {
	found := make([]any, len(records))
	for i, record := range records {
		found[i] = id(record)
	}
	return found
}

func fundIDs(funds []*Fund) []any {
	return ids(funds, func(fund *Fund) any { return fund.ID })
}

func TestAPageFromAnEnvelopeKnowsItsRecordsLinksAndTotals(t *testing.T) {
	page := must(parsePage[Fund]([]byte(`{"data":[{"id":"F1"},{"id":"F2"}],
		"links":{"first":"https://api.givebutter.com/v1/funds?page=1","last":"https://api.givebutter.com/v1/funds?page=3",
			"prev":null,"next":"https://api.givebutter.com/v1/funds?page=2"},
		"meta":{"current_page":1,"from":1,"last_page":3,"per_page":2,"to":2,"total":5}}`)))(t)

	equal(t, fundIDs(page.Data), []any{"F1", "F2"})
	equal(t, []int{page.CurrentPage, page.LastPage, page.PerPage, page.Total, page.From, page.To}, []int{1, 3, 2, 5, 1, 2})
	equal(t, page.Links, Links{
		First: "https://api.givebutter.com/v1/funds?page=1", Last: "https://api.givebutter.com/v1/funds?page=3",
		Next: "https://api.givebutter.com/v1/funds?page=2",
	})
	if !page.HasNext() {
		t.Error("a page with a next link has a next page")
	}
}

func TestTheLastPageHasNoNext(t *testing.T) {
	page := must(parsePage[Fund]([]byte(envelope(`[{"id":"F1"}]`, 1, false))))(t)
	page.next = func(context.Context) (*Page[Fund], error) {
		t.Error("fetched past the end")
		return nil, nil
	}

	if page.HasNext() {
		t.Error("a page whose next link is null has no next page")
	}
	if _, err := page.Next(t.Context()); !errors.Is(err, ErrLastPage) {
		t.Errorf("got %v, want ErrLastPage", err)
	}
}

func TestABareListIsAPageWithoutLinksOrTotals(t *testing.T) {
	page := must(parsePage[Household]([]byte(`[{"id":1},"junk",{"id":2}]`)))(t)

	equal(t, ids(page.Data, func(h *Household) any { return h.ID }), []any{int64(1), int64(2)})
	equal(t, page.Links, Links{})
	equal(t, page.Total, 0)
	if page.HasNext() {
		t.Error("a bare list can't say that a page follows")
	}
}

func TestWithoutLinksTheMetaSaysWhetherMoreFollow(t *testing.T) {
	more := must(parsePage[Fund]([]byte(`{"data":[],"meta":{"current_page":1,"last_page":3}}`)))(t)
	done := must(parsePage[Fund]([]byte(`{"data":[],"meta":{"current_page":3,"last_page":3}}`)))(t)
	bare := must(parsePage[Fund]([]byte(`{"data":[]}`)))(t)

	equal(t, []bool{more.HasNext(), done.HasNext(), bare.HasNext()}, []bool{true, false, false})
	equal(t, len(more.Data), 0)
}

func TestAnAnswerThatHoldsNoListIsAnErrorAndNotAnEmptyPage(t *testing.T) {
	for _, body := range []string{
		``, `null`, `{}`, `{"data":null}`, `{"data":{"id":"F1"}}`, `{"message":"ok"}`, `"text"`, `<html>Maintenance</html>`, `[x`,
	} {
		if page, err := parsePage[Fund]([]byte(body)); !errors.Is(err, errNotAList) {
			t.Errorf("body %q: got %+v, %v", body, page, err)
		}
	}

	page := must(parsePage[Fund]([]byte(`{"data":[],"meta":[],"links":[]}`)))(t)
	equal(t, len(page.Data), 0)
	equal(t, page.HasNext(), false)
}

func TestAListAnsweredWithSomethingElseIsAnError(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/funds", ok(`<html>Maintenance</html>`))

	_, listed := a.client.Funds.List(t.Context(), nil)
	var walked error
	for _, err := range a.client.Funds.All(t.Context(), nil) {
		walked = err
	}

	for _, err := range []error{listed, walked} {
		if err == nil || err.Error() != "givebutter: GET v1/funds: the answer is not a list of records" {
			t.Errorf("got %v", err)
		}
	}
}

func TestAPageNamesTheRecordItCouldNotRead(t *testing.T) {
	_, err := parsePage[Fund]([]byte(`{"data":[{"id":"F1"},{"id":"F2","raised":{"usd":5}}]}`))

	if err == nil || err.Error() != "record 1: field raised: cannot read an object as a number" {
		t.Errorf("got %v", err)
	}
}

func contactIDs(contacts []*Contact) []any {
	return ids(contacts, func(contact *Contact) any { return contact.ID })
}

// collect walks a sequence to its end, failing the test on an error.
func collect[T any](t *testing.T, records iter.Seq2[*T, error]) []*T {
	t.Helper()
	var found []*T
	for record, err := range records {
		if err != nil {
			t.Fatal(err)
		}
		found = append(found, record)
	}
	return found
}

func TestListAsksForOnePageOfTheGivenSize(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts", ok(envelope(`[{"id":1}]`, 1, false)))

	page := must(a.client.Contacts.List(t.Context(), &ContactListOptions{Page: 1, PerPage: 10}))(t)

	equal(t, contactIDs(page.Data), []any{int64(1)})
	equal(t, a.last().query, url.Values{"page": {"1"}, "per_page": {"10"}})
	equal(t, a.last().header.Get("Authorization"), "Bearer gb-key")
}

func TestListWithNoOptionsSendsNoQuery(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts", ok(envelope(`[]`, 1, false)))

	must(a.client.Contacts.List(t.Context(), nil))(t)

	equal(t, a.last().query, url.Values{})
}

func TestNextReadsTheFollowingPageWithTheSameFilters(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts", ok(envelope(`[{"id":1}]`, 1, true)))
	a.on("GET /v1/contacts?page=2", ok(envelope(`[{"id":2}]`, 2, false)))

	first := must(a.client.Contacts.List(t.Context(), &ContactListOptions{PerPage: 1, Type: ContactTypeCompany}))(t)
	second := must(first.Next(t.Context()))(t)

	equal(t, contactIDs(second.Data), []any{int64(2)})
	equal(t, a.last().query, url.Values{"page": {"2"}, "per_page": {"1"}, "type": {"company"}})
	if _, err := second.Next(t.Context()); !errors.Is(err, ErrLastPage) {
		t.Errorf("got %v, want ErrLastPage", err)
	}
	equal(t, len(a.sent()), 2)
}

func TestAllFollowsTheNextLinkAtTheLargestPageSizeAndReadsNoFurtherThanAsked(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts?page=1&per_page=100", ok(envelope(`[{"id":1},{"id":2}]`, 1, true)))
	a.on("GET /v1/contacts?page=2&per_page=100", ok(envelope(`[{"id":3}]`, 2, true)))
	a.on("GET /v1/contacts?page=3&per_page=100", ok(envelope(`[{"id":4}]`, 3, false)))

	contacts := a.client.Contacts.All(t.Context(), nil)
	equal(t, len(a.sent()), 0)

	equal(t, contactIDs(collect(t, contacts)), []any{int64(1), int64(2), int64(3), int64(4)})
	equal(t, len(a.sent()), 3)

	var firstTwo []*Contact
	for contact, err := range contacts {
		if err != nil {
			t.Fatal(err)
		}
		if firstTwo = append(firstTwo, contact); len(firstTwo) == 2 {
			break
		}
	}
	equal(t, contactIDs(firstTwo), []any{int64(1), int64(2)})
	equal(t, len(a.sent()), 4)
}

func TestAllKeepsTheCallersPageSizeFiltersAndStartingPage(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts?page=2", ok(envelope(`[{"id":3}]`, 2, true)))
	a.on("GET /v1/contacts?page=3", ok(envelope(`[{"id":4}]`, 3, false)))

	found := collect(t, a.client.Contacts.All(t.Context(), &ContactListOptions{Page: 2, PerPage: 1, Tags: []string{"Foster"}}))

	equal(t, contactIDs(found), []any{int64(3), int64(4)})
	for _, sent := range a.sent() {
		equal(t, sent.query.Get("per_page"), "1")
		equal(t, sent.query.Get("tags"), "Foster")
	}
}

func TestAllStopsOnAnEmptyPageEvenWithANextLink(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/funds", ok(envelope(`[]`, 1, true)))

	equal(t, len(collect(t, a.client.Funds.All(t.Context(), nil))), 0)
	equal(t, len(a.sent()), 1)
}

func TestAllReadsABareListPageByPageUntilOneIsEmpty(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/households?page=1", ok(`[{"id":1},{"id":2}]`))
	a.on("GET /v1/households?page=2", ok(`[{"id":3}]`))
	a.on("GET /v1/households?page=3", ok(`[]`))

	found := collect(t, a.client.Households.All(t.Context(), &HouseholdListOptions{HeadContactID: 9}))

	equal(t, ids(found, func(h *Household) any { return h.ID }), []any{int64(1), int64(2), int64(3)})
	equal(t, len(a.sent()), 3)
	equal(t, a.last().query.Get("headContactId"), "9")
}

func TestAllStopsWhenABareListRepeats(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/households", ok(`[{"id":1}]`))

	found := collect(t, a.client.Households.All(t.Context(), nil))

	equal(t, ids(found, func(h *Household) any { return h.ID }), []any{int64(1)})
	equal(t, len(a.sent()), 2)
}

func TestAllStopsWhenAPageRepeatsWhateverItsNextLinkSays(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/funds", ok(envelope(`[{"id":"F1"}]`, 1, true)))

	found := collect(t, a.client.Funds.All(t.Context(), nil))

	equal(t, fundIDs(found), []any{"F1"})
	equal(t, len(a.sent()), 2)
}

func TestAllHandsOverAnErrorAndStops(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts?page=1", ok(envelope(`[{"id":1}]`, 1, true)))
	a.on("GET /v1/contacts?page=2", status(403, `{"message":"This action is unauthorized."}`))

	var seen []int64
	var failure error
	for contact, err := range a.client.Contacts.All(t.Context(), nil) {
		if err != nil {
			failure = err
			continue
		}
		seen = append(seen, contact.ID)
	}

	equal(t, seen, []int64{1})
	var forbidden *AuthorizationError
	if !errors.As(failure, &forbidden) {
		t.Errorf("got %v, want an AuthorizationError", failure)
	}
	equal(t, len(a.sent()), 2)
}

func TestAllStopsWhenItsContextIsCancelled(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/contacts", ok(envelope(`[{"id":1}]`, 1, true)))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var failure error
	for _, err := range a.client.Contacts.All(ctx, nil) {
		failure = err
		cancel()
	}

	if !errors.Is(failure, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", failure)
	}
	equal(t, len(a.sent()), 1)
}

func TestUnwrapTakesARecordOutOfItsEnvelopeAndLeavesARecordsOwnDataAlone(t *testing.T) {
	for body, want := range map[string]string{
		`{"data":{"id":1}}`:                      `{"id":1}`,
		`{"data":{"id":1},"links":{},"meta":{}}`: `{"id":1}`,
		`{"data":null}`:                          `null`,
		`{"id":9,"data":{"note":"x"}}`:           `{"id":9,"data":{"note":"x"}}`,
		`{"id":9,"data":null}`:                   `{"id":9,"data":null}`,
		`{"data":[{"id":1}]}`:                    `{"data":[{"id":1}]}`,
		`{"id":1}`:                               `{"id":1}`,
		`[1]`:                                    `[1]`,
	} {
		equal(t, string(unwrap([]byte(body))), want)
	}
}
