package givebutter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGetSendsTheKeyAndDecodesTheAnswer(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", ok(`{"ok":true}`))

	var got map[string]any
	if err := a.client.Get(t.Context(), "v1/things", nil, &got); err != nil {
		t.Fatal(err)
	}

	equal(t, got, map[string]any{"ok": true})
	sent := a.last()
	equal(t, sent.header.Get("Authorization"), "Bearer gb-key")
	equal(t, sent.header.Get("Accept"), "application/json")
	equal(t, sent.header.Get("User-Agent"), "givebutter-go/"+Version)
	equal(t, sent.header.Get("Content-Type"), "")
}

func TestGetSendsTheQuery(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", ok(`[]`))

	query := url.Values{"page": {"2"}, "q": {"a b"}, "contacts": {"1,2"}}
	if err := a.client.Get(t.Context(), "v1/things", query, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.last().query, query)
}

func TestPathsAreJoinedOntoTheBaseWithOrWithoutSlashes(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things/7", ok(`{}`))
	slashed := must(New("k", WithBaseURL(a.server.URL+"/")))(t)

	for _, client := range []*Client{a.client, slashed} {
		for _, path := range []string{"v1/things/7", "/v1/things/7"} {
			if err := client.Get(t.Context(), path, nil, nil); err != nil {
				t.Fatal(err)
			}
		}
	}

	equal(t, a.count("GET", "/v1/things/7"), 4)
}

func TestABaseURLWithAPathKeepsIt(t *testing.T) {
	a := newAPI(t)
	a.on("GET /givebutter/v1/funds", ok(envelope(`[]`, 1, false)))
	client := must(New("k", WithBaseURL(a.server.URL+"/givebutter")))(t)

	if _, err := client.Funds.List(t.Context(), nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.last().path, "/givebutter/v1/funds")
}

func TestEveryVerbSendsItsBodyAsJSON(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/things", ok(`{"id":1}`))
	a.on("PUT /v1/things/1", ok(`{"id":1}`))
	a.on("PATCH /v1/things/1", ok(`{"id":1}`))
	a.on("DELETE /v1/things/1", status(http.StatusNoContent, ""))
	ctx := t.Context()

	var made struct{ ID int }
	if err := a.client.Post(ctx, "v1/things", map[string]string{"name": "Pat"}, &made); err != nil {
		t.Fatal(err)
	}
	equal(t, made.ID, 1)
	equal(t, a.last().body, `{"name":"Pat"}`)
	equal(t, a.last().header.Get("Content-Type"), "application/json")

	if err := a.client.Put(ctx, "v1/things/1", map[string]string{"name": "Sam"}, nil); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().body, `{"name":"Sam"}`)

	if err := a.client.Patch(ctx, "v1/things/1", nil, nil); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().body, "")
	equal(t, a.last().header.Get("Content-Type"), "")

	if err := a.client.Delete(ctx, "v1/things/1", nil); err != nil {
		t.Fatal(err)
	}
	equal(t, a.last().method, "DELETE")
}

func TestAnEmptySuccessLeavesOutAlone(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/things", status(http.StatusNoContent, ""))

	out := map[string]any{"untouched": true}
	if err := a.client.Post(t.Context(), "v1/things", map[string]any{}, &out); err != nil {
		t.Fatal(err)
	}

	equal(t, out, map[string]any{"untouched": true})
	equal(t, a.last().body, `{}`)
}

func TestWaitsForRetryAfterWhenRateLimitedThenSucceeds(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", reply{status: 429, header: map[string]string{"Retry-After": "7"}}, ok(`{"ok":true}`))

	var got map[string]any
	if err := a.client.Get(t.Context(), "v1/things", nil, &got); err != nil {
		t.Fatal(err)
	}

	equal(t, got, map[string]any{"ok": true})
	equal(t, a.waits, []time.Duration{7 * time.Second})
}

func TestBacksOffFurtherEachTimeWithoutRetryAfter(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(503, ""), status(502, ""), ok(`{}`))

	if err := a.client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.waits, []time.Duration{5 * time.Second, 10 * time.Second})
}

func TestNeverWaitsLongerThanTheCapNorLessThanASecond(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things",
		reply{status: 429, header: map[string]string{"Retry-After": "86400"}},
		reply{status: 429, header: map[string]string{"Retry-After": "0"}},
		reply{status: 429, header: map[string]string{"Retry-After": "Wed, 21 Oct 2026 07:28:00 GMT"}},
		ok(`{}`))

	if err := a.client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.waits, []time.Duration{maxWait, time.Second, 15 * time.Second})
	equal(t, waitFor(http.Header{"Retry-After": {"9223372037"}}, 1), maxWait)
	equal(t, waitFor(http.Header{"Retry-After": {"-5"}}, 1), time.Second)
}

func TestGivesUpOnRateLimitingAfterTheRetryLimit(t *testing.T) {
	a := newAPI(t, WithMaxRetries(2))
	a.on("GET /v1/things", reply{status: 429, header: map[string]string{"Retry-After": "1"}})

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var limited *RateLimitError
	if !errors.As(err, &limited) {
		t.Fatalf("got %v, want a RateLimitError", err)
	}
	equal(t, limited.StatusCode, 429)
	equal(t, a.waits, []time.Duration{time.Second, time.Second})
	equal(t, a.count("GET", "/v1/things"), 3)
}

func TestTheDefaultIsFourRetries(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(503, ""))

	_ = a.client.Get(t.Context(), "v1/things", nil, nil)

	equal(t, a.count("GET", "/v1/things"), 5)
	equal(t, a.waits, []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second, 20 * time.Second})
}

func TestAPersistentServerFailureIsAServerError(t *testing.T) {
	a := newAPI(t, WithMaxRetries(2))
	a.on("GET /v1/things", status(500, "boom"))

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var failed *ServerError
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want a ServerError", err)
	}
	equal(t, failed.StatusCode, 500)
	equal(t, string(failed.Body), "boom")
	equal(t, failed.Message, "boom")
	equal(t, a.count("GET", "/v1/things"), 3)

	var client *ClientError
	if errors.As(err, &client) {
		t.Error("a 500 is not a ClientError")
	}
}

func TestAServerErrorThatWillNotPassIsNotRetried(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(501, ""))

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var failed *ServerError
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want a ServerError", err)
	}
	equal(t, len(a.waits), 0)
}

func TestWithNoRetriesTheFirstAnswerStands(t *testing.T) {
	a := newAPI(t, WithMaxRetries(0))
	a.on("GET /v1/things", status(503, ""), ok(`{}`))

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var failed *ServerError
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want a ServerError", err)
	}
	equal(t, a.count("GET", "/v1/things"), 1)
}

func TestARetrySendsTheBodyAgain(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/things", reply{status: 429, header: map[string]string{"Retry-After": "1"}}, ok(`{}`))

	if err := a.client.Post(t.Context(), "v1/things", map[string]string{"name": "Pat"}, nil); err != nil {
		t.Fatal(err)
	}

	sent := a.sent()
	equal(t, len(sent), 2)
	equal(t, sent[1].body, `{"name":"Pat"}`)
}

// A server that fails to answer a write may have carried it out all the
// same, and a transaction made through the API cannot be deleted or changed:
// a gift sent again would be recorded twice. The owner asked for this on
// 2026-12-29: "Only retry writes on 429".
func TestAWriteIsNotSentAgainAfterAServerFailure(t *testing.T) {
	for _, write := range []struct {
		method string
		send   func(a *api) error
	}{
		{"POST", func(a *api) error {
			return a.client.Post(t.Context(), "v1/things", map[string]string{"name": "Pat"}, nil)
		}},
		{"PUT", func(a *api) error {
			return a.client.Put(t.Context(), "v1/things", map[string]string{"name": "Pat"}, nil)
		}},
		{"PATCH", func(a *api) error {
			return a.client.Patch(t.Context(), "v1/things", map[string]string{"name": "Pat"}, nil)
		}},
		{"DELETE", func(a *api) error { return a.client.Delete(t.Context(), "v1/things", nil) }},
	} {
		for _, failure := range []int{500, 502, 503, 504} {
			a := newAPI(t)
			a.on(write.method+" /v1/things", status(failure, ""), ok(`{}`))

			err := write.send(a)

			var failed *ServerError
			if !errors.As(err, &failed) {
				t.Fatalf("%s after a %d: got %v, want a ServerError", write.method, failure, err)
			}
			equal(t, a.count(write.method, "/v1/things"), 1)
			equal(t, len(a.waits), 0)
		}
	}
}

func TestAWriteIsSentAgainWhenGivebutterSaysToSlowDown(t *testing.T) {
	a := newAPI(t)
	a.on("PATCH /v1/things", reply{status: 429, header: map[string]string{"Retry-After": "1"}}, ok(`{}`))

	if err := a.client.Patch(t.Context(), "v1/things", map[string]string{"name": "Pat"}, nil); err != nil {
		t.Fatal(err)
	}
	equal(t, a.count("PATCH", "/v1/things"), 2)
}

func TestAReadIsSentAgainAfterAServerFailure(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(502, ""), ok(`{}`))

	if err := a.client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}
	equal(t, a.count("GET", "/v1/things"), 2)
}

func TestARejectedKeyIsAnAuthenticationErrorAndIsNotRetried(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(401, `{"message":"Unauthenticated."}`))

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var rejected *AuthenticationError
	if !errors.As(err, &rejected) {
		t.Fatalf("got %v, want an AuthenticationError", err)
	}
	equal(t, err.Error(), "givebutter: GET v1/things: HTTP 401: Unauthenticated.")
	equal(t, rejected.Message, "Unauthenticated.")
	equal(t, len(a.waits), 0)
}

func TestEachClientErrorStatusHasItsOwnType(t *testing.T) {
	is := func(target any) func(error) bool {
		return func(err error) bool { return errors.As(err, target) }
	}
	cases := map[int]func(error) bool{
		403: is(new(*AuthorizationError)),
		404: is(new(*NotFoundError)),
		409: is(new(*ConflictError)),
		422: is(new(*ValidationError)),
		418: func(err error) bool { _, plain := err.(*ClientError); return plain },
	}
	for code, matches := range cases {
		a := newAPI(t)
		a.on("GET /v1/things", status(code, `{"message":"no"}`))

		err := a.client.Get(t.Context(), "v1/things", nil, nil)

		if !matches(err) {
			t.Errorf("HTTP %d: got %T", code, err)
		}
		var client *ClientError
		var failed *APIError
		if !errors.As(err, &client) || !errors.As(err, &failed) {
			t.Errorf("HTTP %d: %T is not a ClientError and an APIError", code, err)
			continue
		}
		equal(t, failed.StatusCode, code)
		equal(t, failed.Message, "no")
		equal(t, failed.Method, "GET")
		equal(t, failed.Path, "v1/things")
	}
}

func TestAValidationFailureCarriesTheFieldErrors(t *testing.T) {
	a := newAPI(t)
	body := `{"message":"The primary email is invalid.","errors":{"primary_email":["invalid"],"amount":"too small"}}`
	a.on("POST /v1/things", status(422, body))

	err := a.client.Post(t.Context(), "v1/things", map[string]any{}, nil)

	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("got %v, want a ValidationError", err)
	}
	equal(t, string(invalid.Body), body)
	equal(t, invalid.Fields, map[string][]string{"primary_email": {"invalid"}, "amount": {"too small"}})
	if !strings.Contains(err.Error(), "The primary email is invalid.") {
		t.Errorf("the message is missing from %q", err)
	}
}

func TestAConflictReadsTheMessageNestedUnderError(t *testing.T) {
	a := newAPI(t)
	a.on("DELETE /v1/things/1", status(409, `{"error":{"message":"This campaign has already raised money, and can not be deleted."}}`))

	err := a.client.Delete(t.Context(), "v1/things/1", nil)

	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("got %v, want a ConflictError", err)
	}
	if !strings.Contains(err.Error(), "already raised money") {
		t.Errorf("the message is missing from %q", err)
	}
}

func TestAnErrorWithABodyThatIsNotJSONStillReportsTheStatus(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", reply{status: 404, body: "<html>Not Found</html>", header: map[string]string{"X-Request-Id": "r1"}})

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var missing *NotFoundError
	if !errors.As(err, &missing) {
		t.Fatalf("got %v, want a NotFoundError", err)
	}
	if !strings.Contains(err.Error(), "HTTP 404") {
		t.Errorf("the status is missing from %q", err)
	}
	equal(t, missing.Header.Get("X-Request-Id"), "r1")
}

func TestALongMessageIsCutShort(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(400, strings.Repeat("é", 500)))

	err := a.client.Get(t.Context(), "v1/things", nil, nil)

	var failed *APIError
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want an APIError", err)
	}
	equal(t, failed.Message, strings.Repeat("é", 200))
}

func TestErrorsNeverContainTheKey(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(401, ""))
	client := must(New("s3cret", WithBaseURL(a.server.URL)))(t)

	err := client.Get(t.Context(), "v1/things", nil, nil)

	equal(t, err.Error(), "givebutter: GET v1/things: HTTP 401")

	a.server.Close()
	err = client.Get(t.Context(), "v1/things", nil, nil)
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("got %v", err)
	}
}

func TestAQueryIsKeptOutOfErrorsHoweverItWasGiven(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", status(404, `{"message":"no"}`))
	query := url.Values{"email": {"donor@example.test"}}

	malformed := a.client.Get(t.Context(), "v1/things/%zz", query, nil)
	inPath := a.client.Get(t.Context(), "v1/things?email=donor@example.test", url.Values{"page": {"2"}}, nil)

	if malformed == nil || !strings.HasPrefix(malformed.Error(), "givebutter: GET v1/things/%zz: ") {
		t.Errorf("got %v", malformed)
	}
	equal(t, inPath.Error(), "givebutter: GET v1/things: HTTP 404: no")
	var failed *APIError
	if errors.As(inPath, &failed) {
		equal(t, failed.Path, "v1/things")
	}
	equal(t, a.last().query, url.Values{"email": {"donor@example.test"}, "page": {"2"}})
	for _, err := range []error{malformed, inPath} {
		if strings.Contains(err.Error(), "donor") {
			t.Errorf("the query is in %q", err)
		}
	}
}

func TestPrintingAClientDoesNotPrintItsKey(t *testing.T) {
	client := must(New("s3cret", WithBaseURL("https://gb.example.test")))(t)

	for _, printed := range []string{
		fmt.Sprint(client), fmt.Sprintf("%+v", client), fmt.Sprintf("%#v", client), fmt.Sprintf("%v", *client),
		fmt.Sprintf("%+v", struct{ C *Client }{client}), fmt.Sprintf("%v", client.Contacts),
	} {
		if strings.Contains(printed, "s3cret") {
			t.Errorf("the key is in %q", printed)
		}
	}
	equal(t, fmt.Sprint(client), "givebutter.Client(https://gb.example.test)")
	behindProxy := must(New("k", WithBaseURL("https://user:hunter2@proxy.example.test/gb")))(t)
	equal(t, fmt.Sprint(behindProxy), "givebutter.Client(https://user:xxxxx@proxy.example.test/gb)")
}

func TestATimeoutIsAConnectionErrorNamingTheHost(t *testing.T) {
	a := newAPI(t, WithTimeout(50*time.Millisecond))
	a.on("GET /v1/things", reply{status: 200, body: `{}`, delay: 5 * time.Second})

	err := a.client.Get(t.Context(), "v1/things", url.Values{"email": {"donor@example.test"}}, nil)

	var unreached *ConnectionError
	if !errors.As(err, &unreached) {
		t.Fatalf("got %v, want a ConnectionError", err)
	}
	host := strings.TrimPrefix(a.server.URL, "http://")
	equal(t, unreached.Host, host)
	if !strings.Contains(err.Error(), host) {
		t.Errorf("the host is missing from %q", err)
	}
	if strings.Contains(err.Error(), "donor") {
		t.Errorf("the query is in %q", err)
	}
	var timeout interface{ Timeout() bool }
	if !errors.As(err, &timeout) || !timeout.Timeout() {
		t.Errorf("the cause of %q is not a timeout", err)
	}
}

func TestARefusedConnectionIsAConnectionError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	address := server.URL
	server.Close()
	client := must(New("k", WithBaseURL(address)))(t)

	err := client.Get(t.Context(), "v1/things", nil, nil)

	var unreached *ConnectionError
	if !errors.As(err, &unreached) {
		t.Fatalf("got %v, want a ConnectionError", err)
	}
	var api *APIError
	if errors.As(err, &api) {
		t.Error("an unanswered request is not an APIError")
	}
}

func TestACancelledContextIsItsOwnErrorAndSendsNothing(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/funds/F1", ok(`{}`))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := a.client.Funds.Find(ctx, "F1")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	var unreached *ConnectionError
	if errors.As(err, &unreached) {
		t.Error("the caller's own cancellation is not a ConnectionError")
	}
	equal(t, len(a.sent()), 0)
}

func TestACancelledCallIsCancelledWhateverTheCause(t *testing.T) {
	a := newAPI(t)
	a.client.sleep = sleep
	a.on("GET /v1/funds/F1", reply{status: 429, header: map[string]string{"Retry-After": "60"}})
	cause := &NotFoundError{}
	sending, cancelSending := context.WithCancelCause(t.Context())
	cancelSending(cause)
	waiting, cancelWaiting := context.WithCancelCause(t.Context())
	time.AfterFunc(50*time.Millisecond, func() { cancelWaiting(cause) })

	_, unsent := a.client.Funds.Find(sending, "F1")
	_, cutShort := a.client.Funds.Find(waiting, "F1")

	for _, err := range []error{unsent, cutShort} {
		var missing *NotFoundError
		if !errors.Is(err, context.Canceled) || errors.As(err, &missing) {
			t.Errorf("got %v, want context.Canceled and nothing of the cause", err)
		}
	}
}

func TestADeadlineCutsShortTheWaitBeforeARetry(t *testing.T) {
	a := newAPI(t)
	a.client.sleep = sleep
	a.on("GET /v1/things", reply{status: 429, header: map[string]string{"Retry-After": "60"}})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	started := time.Now()

	err := a.client.Get(ctx, "v1/things", nil, nil)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want context.DeadlineExceeded", err)
	}
	if waited := time.Since(started); waited > 5*time.Second {
		t.Errorf("waited %s for a context that ended after 50ms", waited)
	}
	equal(t, a.count("GET", "/v1/things"), 1)
}

func TestARedirectIsNotFollowed(t *testing.T) {
	a := newAPI(t)
	a.on("POST /v1/things", reply{status: 302, header: map[string]string{"Location": "/v1/elsewhere"}})

	err := a.client.Post(t.Context(), "v1/things", map[string]any{}, nil)

	var refused *ClientError
	if !errors.As(err, &refused) {
		t.Fatalf("got %v, want a ClientError", err)
	}
	equal(t, refused.StatusCode, 302)
	equal(t, len(a.sent()), 1)
}

func TestTheUserAgentCanBeReplaced(t *testing.T) {
	a := newAPI(t, WithUserAgent("myapp/2"))
	a.on("GET /v1/things", ok(`{}`))

	if err := a.client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.last().header.Get("User-Agent"), "myapp/2")
}

func TestACallersHTTPClientIsUsed(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", ok(`{}`))
	var calls int
	transport := roundTripper(func(r *http.Request) (*http.Response, error) {
		calls++
		return http.DefaultTransport.RoundTrip(r)
	})
	client := must(New("k", WithBaseURL(a.server.URL), WithHTTPClient(&http.Client{Transport: transport})))(t)

	if err := client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, calls, 1)
}

func TestAClientIsMadeWhateverTheDefaultTransportIs(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", ok(`{}`))
	standard := http.DefaultTransport
	http.DefaultTransport = roundTripper(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("the library's own client does not go through this")
	})
	defer func() { http.DefaultTransport = standard }()

	client := must(New("k", WithBaseURL(a.server.URL)))(t)

	if err := client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAClientNeedsAKey(t *testing.T) {
	for _, key := range []string{"", " ", "\n"} {
		if _, err := New(key); !errors.Is(err, ErrNoAPIKey) {
			t.Errorf("key %q: got %v, want ErrNoAPIKey", key, err)
		}
	}
}

func TestAKeyReadFromAFileLosesItsNewline(t *testing.T) {
	a := newAPI(t)
	a.on("GET /v1/things", ok(`{}`))
	client := must(New("from-file\n", WithBaseURL(a.server.URL)))(t)

	if err := client.Get(t.Context(), "v1/things", nil, nil); err != nil {
		t.Fatal(err)
	}

	equal(t, a.last().header.Get("Authorization"), "Bearer from-file")
}

func TestABaseURLMustBeOne(t *testing.T) {
	for _, base := range []string{"", "api.givebutter.com", "ftp://api.givebutter.com", "://"} {
		if _, err := New("k", WithBaseURL(base)); err == nil {
			t.Errorf("base URL %q was accepted", base)
		}
	}
	client := must(New("k"))(t)
	equal(t, client.baseURL, DefaultBaseURL)
}

// logged collects what a client logs.
type logged struct {
	mu      sync.Mutex
	records []slog.Record
}

func (l *logged) Enabled(context.Context, slog.Level) bool { return true }
func (l *logged) WithAttrs([]slog.Attr) slog.Handler       { return l }
func (l *logged) WithGroup(string) slog.Handler            { return l }
func (l *logged) Handle(_ context.Context, record slog.Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.records = append(l.records, record)
	return nil
}

func attrs(record slog.Record) map[string]any {
	found := map[string]any{}
	record.Attrs(func(attr slog.Attr) bool {
		found[attr.Key] = attr.Value.Any()
		return true
	})
	return found
}

func TestALoggerSeesEachRequestAndEachRetryButNeverTheKeyOrABody(t *testing.T) {
	log := &logged{}
	a := newAPI(t)
	a.on("POST /v1/funds", reply{status: 429, header: map[string]string{"Retry-After": "3"}}, ok(`{"id":"F1","name":"private answer"}`))
	a.on("GET /v1/funds", ok(envelope(`[]`, 2, false)))
	client := must(New("s3cret", WithBaseURL(a.server.URL), WithLogger(slog.New(log))))(t)
	client.sleep = a.client.sleep

	if _, err := client.Funds.Create(t.Context(), FundParams{Name: "private request"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Funds.List(t.Context(), &ListOptions{Page: 2}); err != nil {
		t.Fatal(err)
	}

	equal(t, len(log.records), 3)
	retry, made, listed := log.records[0], log.records[1], log.records[2]

	equal(t, retry.Level, slog.LevelWarn)
	equal(t, retry.Message, "givebutter retry")
	equal(t, attrs(retry), map[string]any{
		"method": "POST", "path": "v1/funds", "status": int64(429), "wait": 3 * time.Second, "retry": int64(1), "max_retries": int64(4),
	})

	equal(t, made.Level, slog.LevelDebug)
	equal(t, made.Message, "givebutter request")
	equal(t, attrs(made)["method"], any("POST"))
	equal(t, attrs(made)["status"], any(int64(200)))

	equal(t, listed.Level, slog.LevelDebug)
	equal(t, attrs(listed)["path"], any("/v1/funds?page=2"))
	if _, timed := attrs(listed)["duration"].(time.Duration); !timed {
		t.Errorf("no duration in %v", attrs(listed))
	}

	for _, record := range log.records {
		line := record.Message
		for key, value := range attrs(record) {
			line += " " + key + "=" + slog.AnyValue(value).String()
		}
		for _, secret := range []string{"s3cret", "private"} {
			if strings.Contains(line, secret) {
				t.Errorf("%q is in the log line %q", secret, line)
			}
		}
	}
}
