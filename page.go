package givebutter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// maxPerPage is the most records Givebutter puts on a page. All asks for
// this many, so that a long list takes as few requests as it can.
const maxPerPage = 100

// Page is one page of a list: the records, and what Givebutter said about
// where the page sits in the whole list.
//
// The counts come from the "meta" of Givebutter's answer, and are zero
// should a list come without one.
type Page[T any] struct {
	// Data is the records on this page.
	Data []*T

	// CurrentPage counts from 1; LastPage is the number of pages.
	CurrentPage int
	LastPage    int
	// PerPage is the size of a page, and Total the number of records in
	// the whole list.
	PerPage int
	Total   int
	// From and To are the places in the whole list, counting from 1, of
	// this page's first and last records.
	From int
	To   int

	// Links is Givebutter's own addresses for the pages around this one.
	Links Links

	more bool
	next func(context.Context) (*Page[T], error)
	// bare is set for a list that came without Givebutter's envelope, and
	// so without a word on whether more follows. written is the list as it
	// came, by which a page that repeats the one before is known.
	bare    bool
	written []byte
}

// Links is the addresses Givebutter gives for the first, last, previous and
// next pages of a list. One that does not exist is empty.
type Links struct {
	First string `json:"first"`
	Last  string `json:"last"`
	Prev  string `json:"prev"`
	Next  string `json:"next"`
}

// HasNext reports whether Givebutter says another page follows.
func (p *Page[T]) HasNext() bool { return p.more }

// Next fetches the page after this one, with the same filters. After the
// last page it returns ErrLastPage.
func (p *Page[T]) Next(ctx context.Context) (*Page[T], error) {
	if !p.more || p.next == nil {
		return nil, ErrLastPage
	}
	return p.next(ctx)
}

// pageMeta is the part of Givebutter's "meta" a Page carries.
type pageMeta struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	From        int `json:"from"`
	To          int `json:"to"`
}

// errNotAList is the error for an answer to a list that holds none. It is
// an error and not an empty page, because "nothing matched" is an answer a
// caller acts on.
var errNotAList = errors.New("the answer is not a list of records")

// parsePage reads the body of a list: Givebutter's envelope of "data",
// "links" and "meta", or a bare list, which is how households once came.
// Anything in the list that is not an object is passed over.
func parsePage[T any](body []byte) (*Page[T], error) {
	body = bytes.TrimSpace(body)
	if !json.Valid(body) {
		return nil, errNotAList
	}
	page := &Page[T]{bare: kindOf(body) == kindList}
	list := json.RawMessage(body)

	if kindOf(body) == kindObject {
		var envelope struct {
			Data  json.RawMessage `json:"data"`
			Links json.RawMessage `json:"links"`
			Meta  json.RawMessage `json:"meta"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			return nil, errNotAList
		}
		list = bytes.TrimSpace(envelope.Data)
		// Links that are not an object, as an empty list is not, are none.
		var links map[string]json.RawMessage
		_ = json.Unmarshal(envelope.Links, &links)

		var meta pageMeta
		if err := decodeRecord(envelope.Meta, &meta); err != nil {
			return nil, fmt.Errorf("meta: %w", err)
		}
		page.CurrentPage, page.LastPage, page.PerPage = meta.CurrentPage, meta.LastPage, meta.PerPage
		page.Total, page.From, page.To = meta.Total, meta.From, meta.To

		// The next link decides when there is one, null or not. Without
		// it the page numbers do.
		if next, ok := links["next"]; ok {
			page.more = kindOf(bytes.TrimSpace(next)) != kindNull
		} else {
			page.more = meta.CurrentPage > 0 && meta.CurrentPage < meta.LastPage
		}
		for name, to := range map[string]*string{
			"first": &page.Links.First, "last": &page.Links.Last, "prev": &page.Links.Prev, "next": &page.Links.Next,
		} {
			if link, ok := links[name]; ok && kindOf(bytes.TrimSpace(link)) == kindString {
				_ = json.Unmarshal(link, to)
			}
		}
	}

	var items []json.RawMessage
	if kindOf(list) != kindList || json.Unmarshal(list, &items) != nil {
		return nil, errNotAList
	}
	page.written = list
	for i, item := range items {
		if kindOf(bytes.TrimSpace(item)) != kindObject {
			continue
		}
		record := new(T)
		if err := decodeRecord(item, record); err != nil {
			return nil, fmt.Errorf("record %d: %w", i, err)
		}
		page.Data = append(page.Data, record)
	}
	return page, nil
}

// list reads one page of the list at t. The page's Next reads the one after.
func list[T any](ctx context.Context, c *Client, t target, query url.Values) (*Page[T], error) {
	body, err := c.send(ctx, http.MethodGet, t, query, nil)
	if err != nil {
		return nil, err
	}
	page, err := parsePage[T](body)
	if err != nil {
		return nil, fmt.Errorf("givebutter: GET %s: %w", t.path, err)
	}
	following := pageOf(query) + 1
	page.next = func(ctx context.Context) (*Page[T], error) {
		query := cloneQuery(query)
		query.Set("page", strconv.Itoa(following))
		return list[T](ctx, c, t, query)
	}
	return page, nil
}

// all walks every record of the list at t, reading a page when the loop
// reaches it and nothing before the loop starts. It reads the largest pages
// Givebutter allows unless the query sets a size, and stops after a page
// with no next, or an empty one whatever its links say.
//
// A list that comes bare has nothing to say where it ends, and is read page
// by page until one comes back empty. Either kind of list also ends at a
// page that is the same as the one before, which is what an endpoint that
// ignored the page number would send for ever.
func all[T any](ctx context.Context, c *Client, t target, query url.Values) iter.Seq2[*T, error] {
	return func(yield func(*T, error) bool) {
		query := cloneQuery(query)
		if !query.Has("page") {
			query.Set("page", "1")
		}
		if !query.Has("per_page") {
			query.Set("per_page", strconv.Itoa(maxPerPage))
		}
		var before []byte
		page, err := list[T](ctx, c, t, query)
		for {
			if err != nil {
				yield(nil, err)
				return
			}
			if len(page.Data) == 0 || bytes.Equal(page.written, before) {
				return
			}
			for _, record := range page.Data {
				if !yield(record, nil) {
					return
				}
			}
			if !page.bare && !page.HasNext() {
				return
			}
			before = page.written
			page, err = page.next(ctx)
		}
	}
}

// find reads the single record at t. A success with no record in it is an
// error, since a zero record would pass for one that was found.
func find[T any](ctx context.Context, c *Client, t target, query url.Values) (*T, error) {
	answered, err := c.send(ctx, http.MethodGet, t, query, nil)
	if err != nil {
		return nil, err
	}
	read, held, err := record[T](http.MethodGet, t, answered)
	if err == nil && !held {
		return nil, fmt.Errorf("givebutter: GET %s: the answer holds no record", t.path)
	}
	return read, err
}

// write sends a request that changes something and answers the record as
// it then stands, which is an empty record when Givebutter answers with
// nothing. params and extra, when either is not nil, make the body.
func write[T any](ctx context.Context, c *Client, method string, t target, params any, extra map[string]any) (*T, error) {
	var body []byte
	if params != nil || extra != nil {
		var err error
		if body, err = encodeBody(params, extra); err != nil {
			return nil, fmt.Errorf("givebutter: %s %s: encoding the body: %w", method, t.path, err)
		}
	}
	answered, err := c.send(ctx, method, t, nil, body)
	if err != nil {
		return nil, err
	}
	read, _, err := record[T](method, t, answered)
	return read, err
}

// record reads the single record an answer holds, and says whether it held
// one: an empty answer and a null do not.
func record[T any](method string, t target, answered []byte) (read *T, held bool, err error) {
	read = new(T)
	if answered == nil {
		return read, false, nil
	}
	if !json.Valid(answered) {
		return nil, false, fmt.Errorf("givebutter: %s %s: the answer is not JSON", method, t.path)
	}
	inner := bytes.TrimSpace(unwrap(answered))
	if err := decodeRecord(inner, read); err != nil {
		return nil, false, fmt.Errorf("givebutter: %s %s: %w", method, t.path, err)
	}
	return read, kindOf(inner) != kindNull, nil
}

// remove sends a DELETE, whose answer holds nothing worth keeping.
func remove(ctx context.Context, c *Client, t target) error {
	_, err := c.send(ctx, http.MethodDelete, t, nil, nil)
	return err
}

// unwrap takes a single record out of the "data" envelope it sometimes
// comes in. An envelope holds nothing but data, links and meta, so a record
// with a "data" field of its own, as a contact activity has, is left whole.
// An envelope around null is null.
func unwrap(body []byte) []byte {
	var object map[string]json.RawMessage
	if json.Unmarshal(body, &object) != nil {
		return body
	}
	data, wrapped := object["data"]
	data = bytes.TrimSpace(data)
	if !wrapped || (kindOf(data) != kindObject && kindOf(data) != kindNull) {
		return body
	}
	for name := range object {
		if name != "data" && name != "links" && name != "meta" {
			return body
		}
	}
	return data
}
