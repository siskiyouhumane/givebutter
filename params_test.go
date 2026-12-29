package givebutter

import (
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestOptionsAreWrittenAsTheAPISpellsThem(t *testing.T) {
	least := 5.0
	query := encodeQuery(&ContactListOptions{
		Page: 2, PerPage: 50, Type: ContactTypeCompany, CreatedAfter: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		TotalContributionsMin: &least, SortByDesc: "created_at",
	})

	equal(t, query, url.Values{
		"page": {"2"}, "per_page": {"50"}, "type": {"company"}, "createdAfter": {"2024-01-02T03:04:05Z"},
		"totalContributionsMin": {"5"}, "sortByDesc": {"created_at"},
	})
}

func TestAQueryDropsWhatIsNotSetAndWritesTimesListsAndFlags(t *testing.T) {
	pacific := time.FixedZone("PST", -8*60*60)
	listed, none := true, 0.0

	equal(t, encodeQuery(&TransactionListOptions{
		TransactedAfter: time.Date(2024, 5, 6, 0, 8, 9, 0, pacific), Contacts: []int64{1, 2}, Method: MethodCash,
	}), url.Values{"transactedAfter": {"2024-05-06T08:08:09Z"}, "contacts": {"1,2"}, "method": {"cash"}})

	equal(t, encodeQuery(&CampaignListOptions{Public: &listed}), url.Values{"public": {"true"}})
	equal(t, encodeQuery(&CampaignListOptions{Public: new(bool)}), url.Values{"public": {"false"}})
	equal(t, encodeQuery(&ContactListOptions{TotalContributionsMax: &none, Tags: []string{"Foster", "", "Donor"}, Email: []string{}}),
		url.Values{"totalContributionsMax": {"0"}, "tags": {"Foster,Donor"}})
	equal(t, encodeQuery(&ContactListOptions{}), url.Values{})
	equal(t, encodeQuery(&ContactListOptions{CreatedAfter: time.Time{}.In(pacific)}), url.Values{})
	equal(t, encodeQuery((*ContactListOptions)(nil)), url.Values{})
	equal(t, encodeQuery(nil), url.Values{})
}

func TestExtraAddsToAQueryAndWinsOverAField(t *testing.T) {
	query := encodeQuery(&ListOptions{Page: 2, PerPage: 10, Extra: url.Values{"page": {"3"}, "new_filter": {"x"}}})

	equal(t, query, url.Values{"page": {"3"}, "per_page": {"10"}, "new_filter": {"x"}})
}

func TestAPathIsBuiltFromIDsMadeSafe(t *testing.T) {
	equal(t, at("v1/contacts/%s/activities/%s", int64(42), int64(7)), target{path: "v1/contacts/42/activities/7"})
	equal(t, at("v1/transactions/%s", "a b?"), target{path: "v1/transactions/a%20b%3F"})
	equal(t, at("v1/funds/%s", "../contacts/1"), target{path: "v1/funds/..%2Fcontacts%2F1"})
	equal(t, at("v1/funds/%s", "Ab-1_2.3~é"), target{path: "v1/funds/Ab-1_2.3~%C3%A9"})
}

func TestABlankIDIsRefused(t *testing.T) {
	for _, id := range []any{"", " ", "\t\n", ".", "..", int64(0), int64(-1)} {
		if got := at("v1/things/%s", id); !errors.Is(got.err, ErrBlankID) || got.path != "" {
			t.Errorf("id %#v: got %+v, want ErrBlankID", id, got)
		}
	}
}

func TestABodyHoldsOnlyWhatIsSet(t *testing.T) {
	body := must(encodeBody(ContactUpdateParams{FirstName: "Sam", EmailOptIn: new(bool)}, nil))(t)

	sameJSON(t, string(body), `{"first_name":"Sam","email_opt_in":false}`)
}

func TestABodyWritesTimesListsAndNestedParams(t *testing.T) {
	primary := true
	at := time.Date(2026, 12, 1, 20, 0, 37, 123456789, time.FixedZone("PST", -8*60*60))
	body := must(encodeBody(ContactCreateParams{
		FirstName: "Pat", ContactSince: at, Tags: []string{"Foster"},
		Emails:    []ContactEmailParams{{Value: "p@work.test", Type: "work"}},
		Phones:    []ContactPhoneParams{{Value: "+15305550100", IsPrimary: &primary}},
		Addresses: []ContactAddressParams{},
	}, nil))(t)

	sameJSON(t, string(body), `{"first_name":"Pat","contact_since":"2026-12-01","tags":["Foster"],
		"emails":[{"value":"p@work.test","type":"work"}],"phones":[{"value":"+15305550100","is_primary":true}]}`)

	activity := must(encodeBody(ContactActivityParams{OccurredAt: at}, nil))(t)
	sameJSON(t, string(activity), `{"occurred_at":"2026-12-02T04:00:37Z"}`)
}

func TestADayIsSentAsTheDateItShowsInItsOwnZone(t *testing.T) {
	sydney := time.FixedZone("AEDT", 11*60*60)
	midnight := time.Date(2026, 1, 15, 0, 0, 0, 0, sydney)

	sameJSON(t, string(must(encodeBody(ContactUpdateParams{ContactSince: midnight}, nil))(t)), `{"contact_since":"2026-01-15"}`)
	sameJSON(t, string(must(encodeBody(TransactionCreateParams{ContactContactSince: midnight}, nil))(t)), `{"contact_contact_since":"2026-01-15"}`)
	sameJSON(t, string(must(encodeBody(ContactUpdateParams{ContactSince: time.Time{}.In(sydney)}, nil))(t)), `{}`)
}

func TestExtraAddsToABodyAndWinsOverAField(t *testing.T) {
	body := must(encodeBody(ContactUpdateParams{FirstName: "Sam", Note: "kept"}, map[string]any{
		"first_name": "Pat", "tags": []string{}, "dob": nil, "custom_fields": []map[string]any{{"id": 1, "value": "x"}},
	}))(t)

	sameJSON(t, string(body), `{"first_name":"Pat","note":"kept","tags":[],"dob":null,"custom_fields":[{"id":1,"value":"x"}]}`)
}

func TestAnEmptyParamsIsAnEmptyObject(t *testing.T) {
	equal(t, string(must(encodeBody(FundParams{}, nil))(t)), `{}`)
	equal(t, string(must(encodeBody(nil, nil))(t)), `{}`)
}

func TestASettingsValueIsSentAsItIsEvenWhenFalse(t *testing.T) {
	body := must(encodeBody(CampaignParams{Settings: []CampaignSettingParams{
		{Name: "hide_money_raised", Value: false}, {Name: "theme_color", Value: "#ff0000"}, {Name: "default_fund"},
	}}, nil))(t)

	sameJSON(t, string(body), `{"settings":[{"name":"hide_money_raised","value":false},
		{"name":"theme_color","value":"#ff0000"},{"name":"default_fund"}]}`)
}
