package givebutter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// reply is one answer the stand-in API gives.
type reply struct {
	status int
	body   string
	header map[string]string
	// delay is how long the answer is held back.
	delay time.Duration
}

func ok(body string) reply { return reply{status: http.StatusOK, body: body} }

func status(code int, body string) reply { return reply{status: code, body: body} }

// request is one request the stand-in API was sent.
type request struct {
	method string
	// path is the path as it went over the wire, escapes and all.
	path   string
	query  url.Values
	header http.Header
	body   string
}

// api stands in for Givebutter. Each route answers with its replies in
// turn, the last one again and again, and every request is remembered.
type api struct {
	t      *testing.T
	server *httptest.Server
	client *Client

	mu       sync.Mutex
	routes   map[string][]reply
	requests []request
	// waits is how long the client waited before each retry.
	waits []time.Duration
}

// newAPI starts a stand-in API and a client pointed at it, whose key is
// "gb-key" and whose waits between retries are recorded and not waited.
func newAPI(t *testing.T, options ...Option) *api {
	t.Helper()
	a := &api{t: t, routes: map[string][]reply{}}
	a.server = httptest.NewServer(http.HandlerFunc(a.serve))
	t.Cleanup(a.server.Close)

	client, err := New("gb-key", append([]Option{WithBaseURL(a.server.URL)}, options...)...)
	if err != nil {
		t.Fatal(err)
	}
	client.sleep = func(ctx context.Context, wait time.Duration) error {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.waits = append(a.waits, wait)
		return ctx.Err()
	}
	a.client = client
	return a
}

// on sets the answers to a route, written "GET /v1/contacts". A route may
// name a query too ("GET /v1/contacts?page=2"), and is then chosen for a
// request whose query holds at least those values.
func (a *api) on(route string, replies ...reply) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.routes[route] = replies
}

func (a *api) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	a.mu.Lock()
	a.requests = append(a.requests, request{
		method: r.Method, path: r.URL.EscapedPath(), query: r.URL.Query(), header: r.Header.Clone(), body: string(body),
	})
	route := a.match(r)
	var answer reply
	if replies := a.routes[route]; len(replies) > 0 {
		answer = replies[0]
		if len(replies) > 1 {
			a.routes[route] = replies[1:]
		}
	}
	a.mu.Unlock()

	if answer.status == 0 {
		a.t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
		http.Error(w, "no such route in this test", http.StatusNotImplemented)
		return
	}
	if answer.delay > 0 {
		select {
		case <-time.After(answer.delay):
		case <-r.Context().Done():
			return
		}
	}
	for name, value := range answer.header {
		w.Header().Set(name, value)
	}
	if answer.body != "" {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(answer.status)
	_, _ = io.WriteString(w, answer.body)
}

// match finds the route for a request: the one naming the most of its
// query, or the one naming none.
func (a *api) match(r *http.Request) string {
	plain := r.Method + " " + r.URL.EscapedPath()
	best, most := plain, -1
	for route := range a.routes {
		path, rawQuery, _ := strings.Cut(route, "?")
		if path != plain {
			continue
		}
		wanted, _ := url.ParseQuery(rawQuery)
		matches := true
		for name, values := range wanted {
			if r.URL.Query().Get(name) != values[0] {
				matches = false
			}
		}
		if matches && len(wanted) > most {
			best, most = route, len(wanted)
		}
	}
	return best
}

// sent returns the requests made so far.
func (a *api) sent() []request {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]request(nil), a.requests...)
}

// last returns the newest request, failing the test when there is none.
func (a *api) last() request {
	a.t.Helper()
	sent := a.sent()
	if len(sent) == 0 {
		a.t.Fatal("no request was made")
	}
	return sent[len(sent)-1]
}

// count is how many requests were made to a method and path.
func (a *api) count(method, path string) int {
	total := 0
	for _, r := range a.sent() {
		if r.method == method && r.path == path {
			total++
		}
	}
	return total
}

// envelope is Givebutter's list envelope around records, with a next link
// when more pages follow.
func envelope(records string, page int, more bool) string {
	next := "null"
	if more {
		next = `"https://api.givebutter.com/v1/things?page=` + strconv.Itoa(page+1) + `"`
	}
	return `{"data":` + records + `,"links":{"first":"https://api.givebutter.com/v1/things?page=1","prev":null,"next":` + next +
		`},"meta":{"current_page":` + strconv.Itoa(page) + `,"per_page":2,"total":4}}`
}

// sameJSON fails the test unless got and want are the same JSON value,
// whatever the order of their keys.
func sameJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("not JSON: %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("not JSON: %q: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON differs:\n got %s\nwant %s", got, want)
	}
}

// equal fails the test unless got is want.
func equal[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

// must fails the test on an error and otherwise hands the value on.
func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}
