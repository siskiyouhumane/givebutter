package givebutter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is this library's version, which the default User-Agent carries.
const Version = "0.2.0"

// DefaultBaseURL is where Givebutter's API lives. The versioned part of a
// path ("v1", "sso/v1") belongs to each request and not to the base.
const DefaultBaseURL = "https://api.givebutter.com"

// The defaults a Client starts from.
const (
	DefaultMaxRetries     = 4
	DefaultTimeout        = 60 * time.Second
	DefaultConnectTimeout = 15 * time.Second
)

// ErrNoAPIKey is returned by New when the key is blank.
var ErrNoAPIKey = errors.New("givebutter: an API key is required (keys are made in the Givebutter dashboard under Settings, Integrations, API Keys)")

// Client talks to the Givebutter API with one API key. Make one with New and
// share it: it is safe for use by several goroutines at once.
type Client struct {
	Campaigns    *CampaignsService
	Contacts     *ContactsService
	Funds        *FundsService
	Households   *HouseholdsService
	Messages     *MessagesService
	Payouts      *PayoutsService
	Plans        *PlansService
	Pledges      *PledgesService
	Tickets      *TicketsService
	Transactions *TransactionsService
	Webhooks     *WebhooksService
	SSO          *SSOService

	baseURL    string
	apiKey     string
	userAgent  string
	maxRetries int
	http       *http.Client
	logger     *slog.Logger

	// sleep waits between retries. It is a field so that tests need not
	// wait for real.
	sleep func(context.Context, time.Duration) error
}

// service is what every group of endpoints is made of.
type service struct {
	client *Client
}

// Option changes one setting of a Client as New makes it.
type Option func(*settings)

type settings struct {
	baseURL        string
	userAgent      string
	maxRetries     int
	timeout        time.Duration
	connectTimeout time.Duration
	httpClient     *http.Client
	logger         *slog.Logger
}

// WithBaseURL points the client somewhere other than DefaultBaseURL, such as
// a proxy or a test server. A path in it is kept: with
// "https://proxy.example/givebutter", contacts are read from
// "https://proxy.example/givebutter/v1/contacts".
func WithBaseURL(baseURL string) Option {
	return func(s *settings) { s.baseURL = baseURL }
}

// WithMaxRetries sets how many times a request is sent again after a 429,
// or a read after a 500, 502, 503 or 504, in place of DefaultMaxRetries. A
// write is never sent again after a server failure: see retriable. Zero turns retries
// off.
func WithMaxRetries(retries int) Option {
	return func(s *settings) { s.maxRetries = max(retries, 0) }
}

// WithTimeout sets how long one attempt at a request may take, from
// connecting to the last byte of the answer, in place of DefaultTimeout.
// Waits between retries are not counted; a deadline on the context covers
// the whole call.
func WithTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.timeout = timeout }
}

// WithConnectTimeout sets how long connecting to Givebutter may take, the
// TLS handshake included, in place of DefaultConnectTimeout.
func WithConnectTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.connectTimeout = timeout }
}

// WithUserAgent replaces the User-Agent header, which is otherwise
// "givebutter-go/" followed by Version.
func WithUserAgent(userAgent string) Option {
	return func(s *settings) { s.userAgent = userAgent }
}

// WithLogger gives the client a logger. It gets one line at debug level for
// each request, with the method, the path and query, the status and the time
// taken, and one at warn level for each retry. The API key and the bodies of
// requests and answers are never logged. The debug line does carry the query,
// so a filter such as an email address appears in it.
func WithLogger(logger *slog.Logger) Option {
	return func(s *settings) { s.logger = logger }
}

// WithHTTPClient makes the client send its requests through httpClient,
// whose timeouts, transport and handling of redirects are then used as they
// are: WithTimeout and WithConnectTimeout no longer apply.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(s *settings) { s.httpClient = httpClient }
}

// New makes a Client for the account apiKey belongs to. It returns
// ErrNoAPIKey for a blank key and an error for a base URL that is not one;
// nothing is sent until the client is used.
func New(apiKey string, options ...Option) (*Client, error) {
	s := settings{
		baseURL:        DefaultBaseURL,
		userAgent:      "givebutter-go/" + Version,
		maxRetries:     DefaultMaxRetries,
		timeout:        DefaultTimeout,
		connectTimeout: DefaultConnectTimeout,
	}
	for _, option := range options {
		option(&s)
	}

	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, ErrNoAPIKey
	}
	base, err := url.Parse(s.baseURL)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return nil, fmt.Errorf("givebutter: %q is not a base URL", s.baseURL)
	}

	c := &Client{
		baseURL:    strings.TrimRight(s.baseURL, "/"),
		apiKey:     apiKey,
		userAgent:  s.userAgent,
		maxRetries: s.maxRetries,
		http:       s.httpClient,
		logger:     s.logger,
		sleep:      sleep,
	}
	if c.http == nil {
		c.http = newHTTPClient(s.timeout, s.connectTimeout)
	}

	shared := &service{client: c}
	c.Campaigns = (*CampaignsService)(shared)
	c.Contacts = (*ContactsService)(shared)
	c.Funds = (*FundsService)(shared)
	c.Households = (*HouseholdsService)(shared)
	c.Messages = (*MessagesService)(shared)
	c.Payouts = (*PayoutsService)(shared)
	c.Plans = (*PlansService)(shared)
	c.Pledges = (*PledgesService)(shared)
	c.Tickets = (*TicketsService)(shared)
	c.Transactions = (*TransactionsService)(shared)
	c.Webhooks = (*WebhooksService)(shared)
	c.SSO = (*SSOService)(shared)
	return c, nil
}

// String describes the client without its key, so that printing or logging
// one gives nothing away.
func (c Client) String() string {
	where := "?"
	if base, err := url.Parse(c.baseURL); err == nil {
		where = base.Redacted()
	}
	return "givebutter.Client(" + where + ")"
}

// GoString is String, for the %#v verb.
func (c Client) GoString() string { return c.String() }

// newHTTPClient is the client used when the caller brings none. It does not
// follow redirects: Go would turn a redirected POST into a GET, and a write
// that was not carried out must not look like one that was.
func newHTTPClient(timeout, connectTimeout time.Duration) *http.Client {
	// A program may have put something else in http.DefaultTransport.
	transport := &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: true}
	if standard, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = standard.Clone()
	}
	transport.DialContext = (&net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = connectTimeout
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// sleep waits for d, or returns early with the context's error.
func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Get sends a GET to an endpoint this library has no method for, as Post,
// Put, Patch and Delete send the other verbs. The path is relative to the
// base URL ("v1/contacts"). A body, when not nil, is sent as JSON, and the
// answer's JSON is decoded into out, when not nil, as encoding/json would:
// nothing is unwrapped. Failures are the error types the services return.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.raw(ctx, http.MethodGet, path, query, nil, out)
}

// Post sends a POST: see Get.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.raw(ctx, http.MethodPost, path, nil, body, out)
}

// Put sends a PUT: see Get.
func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.raw(ctx, http.MethodPut, path, nil, body, out)
}

// Patch sends a PATCH: see Get.
func (c *Client) Patch(ctx context.Context, path string, body, out any) error {
	return c.raw(ctx, http.MethodPatch, path, nil, body, out)
}

// Delete sends a DELETE: see Get.
func (c *Client) Delete(ctx context.Context, path string, out any) error {
	return c.raw(ctx, http.MethodDelete, path, nil, nil, out)
}
