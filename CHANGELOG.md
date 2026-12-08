# Changelog

## 0.1.0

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
