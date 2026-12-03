# Changelog

## 0.1.0

- A record with a `data` field of its own, such as a contact activity, is
  no longer mistaken for Givebutter's response envelope. A blank id in a path
  raises instead of naming the collection.
- Module-level configuration (`Givebutter.configure`, `Givebutter.client`) and an
  optional logger that sees each request and retry.
- First release: every endpoint of the Givebutter API, with pagination,
  retries and typed records. Extracted from
  [giveluv](https://github.com/siskiyouhumane/giveluv).
