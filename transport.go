package givebutter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// How long to wait before sending a request again. Givebutter says how long
// with Retry-After when it rate limits; without one the wait grows by
// defaultWait with each retry. Either way it stays within a second and
// maxWait.
const (
	defaultWait = 5 * time.Second
	maxWait     = 120 * time.Second
)

// answer is what one attempt at a request came back with.
type answer struct {
	status int
	header http.Header
	body   []byte
}

// send carries out one call: the request, the retries its answers earn it
// (see retriable), and the debug line. It returns the body of a
// success, nil when that was empty, and otherwise one of this package's
// errors.
func (c *Client) send(ctx context.Context, method string, t target, query url.Values, body []byte) ([]byte, error) {
	if t.err != nil {
		return nil, t.err
	}
	// A path the caller wrote out may carry a query of its own. It is
	// sent, and kept out of errors and the warn line as any query is.
	path, _, _ := strings.Cut(t.path, "?")
	address := c.baseURL + "/" + strings.TrimLeft(t.path, "/")
	if len(query) > 0 {
		separator := "?"
		if strings.Contains(address, "?") {
			separator = "&"
		}
		address += separator + query.Encode()
	}

	started := time.Now()
	var got *answer
	for retries := 0; ; {
		var err error
		got, err = c.attempt(ctx, method, path, address, body)
		if err != nil {
			return nil, err
		}
		if !retriable(method, got.status) || retries >= c.maxRetries {
			break
		}
		retries++
		wait := waitFor(got.header, retries)
		if c.logger != nil {
			c.logger.WarnContext(ctx, "givebutter retry", "method", method, "path", path, "status", got.status,
				"wait", wait, "retry", retries, "max_retries", c.maxRetries)
		}
		if err := c.sleep(ctx, wait); err != nil {
			return nil, fmt.Errorf("givebutter: %s %s: %w", method, path, err)
		}
	}
	if c.logger != nil {
		uri := address
		if parsed, err := url.Parse(address); err == nil {
			uri = parsed.RequestURI()
		}
		c.logger.DebugContext(ctx, "givebutter request", "method", method, "path", uri, "status", got.status,
			"duration", time.Since(started))
	}

	if got.status >= 200 && got.status < 300 {
		if len(bytes.TrimSpace(got.body)) == 0 {
			return nil, nil
		}
		return got.body, nil
	}
	return nil, newAPIError(method, path, got)
}

// attempt sends the request once and reads the whole answer.
func (c *Client) attempt(ctx context.Context, method, path, address string, body []byte) (*answer, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, address, reader)
	if err != nil {
		return nil, fmt.Errorf("givebutter: %s %s: %w", method, path, withoutAddress(err))
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, unanswered(ctx, method, path, request.URL.Host, err)
	}
	defer response.Body.Close()
	read, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, unanswered(ctx, method, path, request.URL.Host, err)
	}
	return &answer{status: response.StatusCode, header: response.Header, body: read}, nil
}

// unanswered is the error for a request that got no answer. When the
// caller's context ended, that is the error; anything else is a
// ConnectionError.
func unanswered(ctx context.Context, method, path, host string, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("givebutter: %s %s: %w", method, path, ctx.Err())
	}
	return &ConnectionError{Host: host, Err: withoutAddress(err)}
}

// withoutAddress takes the address off an error from net/http, which
// quotes the whole of it: its query may hold a donor's email.
func withoutAddress(err error) error {
	var wrapped *url.Error
	if errors.As(err, &wrapped) {
		return wrapped.Err
	}
	return err
}

// retriable tells whether a request that got this answer is sent again. A
// 429 always is: Givebutter turned the request away before doing anything
// with it. A server failure that may pass is another matter, since the
// server may have carried the request out before it failed to say so, and
// a gift recorded twice cannot be taken back: Givebutter's API can neither
// delete nor change a transaction it created. So only a request that
// changes nothing is sent again after one.
func retriable(method string, status int) bool {
	switch status {
	case http.StatusTooManyRequests:
		return true
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return method == http.MethodGet || method == http.MethodHead
	}
	return false
}

// waitFor is how long to wait before retry number retries. Retry-After is
// honoured as a count of seconds, which is how Givebutter sends it.
func waitFor(header http.Header, retries int) time.Duration {
	wait := defaultWait * time.Duration(retries)
	if seconds, err := strconv.Atoi(strings.TrimSpace(header.Get("Retry-After"))); err == nil {
		wait = time.Duration(min(seconds, int(maxWait/time.Second))) * time.Second
	}
	return min(max(wait, time.Second), maxWait)
}

// raw is a request to a path the caller wrote out: see Client.Get.
func (c *Client) raw(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var encoded []byte
	if body != nil {
		var err error
		if encoded, err = json.Marshal(body); err != nil {
			return fmt.Errorf("givebutter: %s %s: encoding the body: %w", method, path, err)
		}
	}
	answered, err := c.send(ctx, method, target{path: path}, query, encoded)
	if err != nil || out == nil || answered == nil {
		return err
	}
	if err := json.Unmarshal(answered, out); err != nil {
		return fmt.Errorf("givebutter: %s %s: reading the answer: %w", method, path, err)
	}
	return nil
}
