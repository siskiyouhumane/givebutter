# Changelog

## 0.2.0

The library is now written in Go, as the module
`github.com/siskiyouhumane/givebutter`. The Ruby gem stays at 0.1.0 on the
`ruby` branch.

It does what the gem did: every endpoint of the Givebutter API, one page
or a walk over them all, retries on 429 and passing server errors, typed
records and an error type per kind of failure. What changed with the
language, and what was learned from the API while porting:

- A write is sent again only after a 429. The gem sent any request again
  after a 500, 502, 503 or 504 as well; a read still is, but a write that
  Givebutter may already have carried out is not, since a transaction made
  through the API can be neither changed nor deleted.
- Every call takes a `context.Context`. `All` is an iterator that fetches a
  page as the loop reaches it.
- List filters and the fields of a write are typed structs, each with an
  `Extra` for what the library has no field for. A field left zero is not
  sent.
- A client is made with `givebutter.New` and options. There is no shared,
  package-wide configuration.
- `Contacts.Archive` is the gem's `contacts.delete`, named for what
  Givebutter does.
- A value that can't be read as its field's type is an error naming the
  field, where the gem handed the value back as it came. A success that
  holds no list, or a read that holds no record, is an error too, where
  the gem gave an empty page or an empty record.
- A recurring plan's `fee_covered` is read as the amount it is. The gem
  read it as a flag, and so as false whatever it held.
- An event's times and a plan's, which Givebutter writes without a zone,
  are read as times, in UTC. The gem handed them back as strings.
- Households are read from Givebutter's usual list envelope, which they
  now come in, with totals. A list that comes bare is still walked until a
  page is empty, and any walk ends at a page that repeats the one before.
- An id is always escaped in a path, a slash included, and an id of zero or
  of dots alone is refused as a blank one is.
- Redirects are not followed.

## 0.1.0

The Ruby gem.

- The `method` field on transactions, plans and payouts reads as a field,
  but given a name the reader still answers as `Object#method` does.
- `each` sends one `page` and one `per_page` even when given either as a
  string key.
- Ids are percent-encoded without the URI escape Ruby 3.4 deprecates.
- A record with a `data` field of its own, such as a contact activity, is
  no longer mistaken for Givebutter's response envelope. A blank id in a path
  raises instead of naming the collection.
- Module-level configuration (`Givebutter.configure`, `Givebutter.client`) and an
  optional logger that sees each request and retry.
- First release: every endpoint of the Givebutter API, with pagination,
  retries and typed records. Extracted from
  [giveluv](https://github.com/siskiyouhumane/giveluv).
