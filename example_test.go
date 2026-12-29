package givebutter_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/siskiyouhumane/givebutter"
)

// standIn answers as Givebutter would, so that the examples run without
// reaching it. A real program leaves WithBaseURL out.
func standIn() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/contacts", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `{"data":[{"id":3,"first_name":"Sam","tags":[]}],"links":{"next":null},"meta":{"current_page":2,"total":3}}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":1,"first_name":"Pat","tags":["Foster"]},{"id":2,"first_name":"Kim","tags":[]}],
			"links":{"next":"https://api.givebutter.com/v1/contacts?page=2"},"meta":{"current_page":1,"total":3}}`)
	})
	mux.HandleFunc("POST /v1/transactions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		fmt.Fprint(w, `{"message":"The transacted at must be a date before now.","errors":{"transacted_at":["The transacted at must be a date before now."]}}`)
	})
	return httptest.NewServer(mux)
}

func ExampleContactsService_List() {
	server := standIn()
	defer server.Close()
	client, err := givebutter.New("your-api-key", givebutter.WithBaseURL(server.URL))
	if err != nil {
		fmt.Println(err)
		return
	}

	page, err := client.Contacts.List(context.Background(), &givebutter.ContactListOptions{PerPage: 2})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(page.Data), "of", page.Total, "contacts; more:", page.HasNext())
	// Output: 2 of 3 contacts; more: true
}

func ExampleContactsService_All() {
	server := standIn()
	defer server.Close()
	client, err := givebutter.New("your-api-key", givebutter.WithBaseURL(server.URL))
	if err != nil {
		fmt.Println(err)
		return
	}

	for contact, err := range client.Contacts.All(context.Background(), nil) {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(contact.ID, contact.FirstName, contact.HasTag("foster"))
	}
	// Output:
	// 1 Pat true
	// 2 Kim false
	// 3 Sam false
}

func ExampleValidationError() {
	server := standIn()
	defer server.Close()
	client, err := givebutter.New("your-api-key", givebutter.WithBaseURL(server.URL))
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = client.Transactions.Create(context.Background(), givebutter.TransactionCreateParams{
		ContactID: 42, CampaignCode: "ABC123", Amount: 25, Method: givebutter.MethodCash,
		TransactedAt: time.Now().Add(time.Hour),
	})
	var invalid *givebutter.ValidationError
	if errors.As(err, &invalid) {
		fmt.Println(invalid.StatusCode, invalid.Fields["transacted_at"])
	}
	// Output: 422 [The transacted at must be a date before now.]
}
