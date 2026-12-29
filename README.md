# givebutter

A Go client for the [Givebutter](https://givebutter.com) API. It covers
every endpoint in [Givebutter's API reference](https://docs.givebutter.com/api-reference/authentication):
campaigns, contacts, transactions, funds, households, recurring plans,
pledges, tickets, payouts, messages, webhooks and the SSO account endpoints.

> Built and maintained by the [Siskiyou Humane Society](https://siskiyouhumane.org),
> a nonprofit animal shelter in Siskiyou County, California. If this library is useful
> to you, please consider [making a donation](https://siskiyouhumane.org/support/donate)
> to help the animals in our care.

- No dependencies beyond Go's standard library.
- Pagination handled for you: `List` gives one page, `All` walks them all,
  fetching each page as the loop reaches it.
- Waits out rate limits (`429`, honouring `Retry-After`) and, for a read,
  passing server errors, with a capped back-off, before giving up. A write
  is never sent twice on the strength of a server error.
- Typed records with a field for every documented field, times as
  `time.Time`, flags as `bool`, nested records typed, and the JSON as
  Givebutter sent it still there.
- One error type per kind of failure, so callers can tell a bad key from a
  validation problem.
- A `context.Context` on every call, for deadlines and cancellation.

The Ruby gem this library replaces is on the
[`ruby` branch](https://github.com/siskiyouhumane/givebutter/tree/ruby).

## Install

Requires Go 1.27.5 or newer.

```sh
go get github.com/siskiyouhumane/givebutter
```

## Use

```go
import "github.com/siskiyouhumane/givebutter"

client, err := givebutter.New(os.Getenv("GIVEBUTTER_API_KEY"))
if err != nil {
	return err
}

// One page (Givebutter's default is 20 records, up to 100)
page, err := client.Contacts.List(ctx, &givebutter.ContactListOptions{
	PerPage: 100, Type: givebutter.ContactTypeIndividual,
})
if err != nil {
	return err
}
for _, contact := range page.Data {
	fmt.Println(contact.PrimaryEmail)
}
fmt.Println(page.Total, page.HasNext()) // 1234 true
page, err = page.Next(ctx)              // the following page

// Every record, page after page, lazily
recent := &givebutter.ContactListOptions{CreatedAfter: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
for contact, err := range client.Contacts.All(ctx, recent) {
	if err != nil {
		return err
	}
	fmt.Println(contact.FirstName, contact.LastName, contact.Tags)
}

// One record
contact, err := client.Contacts.Find(ctx, 42)
if err != nil {
	return err
}
fmt.Println(contact.Emails[0].Value, contact.IsEmailSubscribed)
if contact.PrimaryAddress != nil { // nil when there is none
	fmt.Println(contact.PrimaryAddress.City)
}
fmt.Println(string(contact.Raw)) // every field the API sent, as JSON

// Writes take a struct of the API's fields; a field left zero is not sent
contact, err = client.Contacts.Create(ctx, givebutter.ContactCreateParams{
	FirstName: "Pat", LastName: "Adopter", PrimaryEmail: "pat@example.com",
	Tags: []string{"Adopter"}, EmailSubscription: new(true),
})
contact, err = client.Contacts.Update(ctx, contact.ID, givebutter.ContactUpdateParams{
	FirstName: "Pat", LastName: "Adopter",
	Phones:    []givebutter.ContactPhoneParams{{Value: "+15305550100", IsPrimary: new(true)}},
})
contact, err = client.Contacts.AddTags(ctx, contact.ID, "Foster", "Volunteer") // keeps the others
contact, err = client.Contacts.SyncTags(ctx, contact.ID, "Adopter")            // replaces them all

transaction, err := client.Transactions.Create(ctx, givebutter.TransactionCreateParams{
	ContactID: contact.ID, CampaignCode: "ABC123", Amount: 25,
	Method: givebutter.MethodCash, TransactedAt: time.Now(), InternalNote: "Gala",
})
```

API keys come from the Givebutter dashboard under Settings, Integrations,
API Keys. `go doc github.com/siskiyouhumane/givebutter` has the whole
reference.

### Resources

Each group of endpoints is a service on the client. `List` and `All` take
the service's options, or `nil` for none.

| `client.`  | Methods |
| --- | --- |
| `Campaigns` | `List`, `All`, `Find`, `Create`, `Update`, `Delete`; `Members(id)`, `Teams(id)`: `List`, `All`, `Find`, `Delete`; `Tickets(id)`: `List`, `All`, `Find`, `Create`; `DiscountCodes(id)`: `List`, `All`, `Find`, `Create`, `Update`, `Delete` |
| `Contacts` | `List`, `All`, `Find`, `Create`, `Update`, `Archive`, `Restore`, `AddTags`, `RemoveTags`, `SyncTags`; `Activities(id)`: `List`, `All`, `Find`, `Create`, `Update`, `Delete` |
| `Transactions` | `List`, `All`, `Find`, `Create`, `Update` |
| `Funds` | `List`, `All`, `Find`, `Create`, `Update`, `Delete` |
| `Households` | `List`, `All`, `Find`, `Create`, `Update`, `Delete`; `Contacts(id)`: `List`, `All`, `Find`, `Add`, `Remove` |
| `Plans` | `List`, `All`, `Find`, `FindWith` |
| `Pledges`, `Tickets`, `Payouts`, `Messages` | `List`, `All`, `Find` |
| `Webhooks` | `List`, `All`, `Find`, `Create`, `Update`, `Delete`; `Activities(id)`: `List`, `All`, `Find` |
| `SSO` | `Account`, `Campaign` |

List filters are fields of an options struct and are sent as Givebutter
spells them: `CreatedAfter` becomes `createdAfter`. Times are `time.Time`
and lists (such as `Contacts` or `Tags`) are slices. A list's options have
an `Extra`, a `url.Values`, for a filter the library has no field for.

Writes take a params struct. A field left zero is not sent, so an update
changes only what it names. Where zero is itself worth sending, as with a
flag to turn off, the field is a pointer: `SMSOptIn: new(false)`. A time is
sent in UTC, and a day (`ContactSince`) as the date it shows in its own
zone. Every params struct has an `Extra`, a `map[string]any`, which is
sent as well: for a field the struct has none for, or to send a `nil`.

For an endpoint the library doesn't know yet, `client.Get`, `Post`, `Put`,
`Patch` and `Delete` take a path relative to the API host (`"v1/contacts"`)
and decode the answer's JSON into a value of yours.

An id is an `int64` or a `string`, as Givebutter has it: contacts,
campaigns, households, pledges and messages are numbered, while
transactions, funds, plans, tickets, payouts and webhooks have strings. A
blank id (empty, zero, or dots alone) is refused with `ErrBlankID` before
anything is sent, and an id is always escaped, so it can't reach past its
own place in the path.

### Pages

`List` answers a `*givebutter.Page`: its records in `Data`, the counts
`Total`, `CurrentPage`, `LastPage`, `PerPage`, `From` and `To` from
Givebutter's `meta`, its `Links`, and `HasNext` and `Next` for what
follows. `Next` after the last page returns `ErrLastPage`.

`All` returns an iterator (`iter.Seq2`) over every record. It asks for
pages of 100 unless the options set a size, makes no request until the loop
starts, and none past the point where the loop stops. An error ends the
walk: the loop sees it once, as its second value.

A success that holds no list is an error and not an empty page, and
`Find` answered with no record is an error and not an empty record, so
that "nothing there" is only ever Givebutter's own word.

### Records

A record is a struct: `givebutter.Contact`, `givebutter.Transaction` and so
on. A field Givebutter leaves out, or sends as null, is zero, so a time
that is not set answers true to `IsZero`. A record that came with nested
ones holds them typed (`contact.Addresses`, `transaction.LineItems`,
`campaign.Event`), with a nil pointer for one that is not there. `Raw` is
the record as it came, for a field this library has no name for.

Givebutter does not spell a value one way, so reading is forgiving: an id
or an amount may be a number or a string of one, a flag `true`, `1` or
`"1"`, a time in any of its three formats, and an empty object an empty
list. What can't be read as its field's type at all is an error that names
the field, and never the value. The records read the same way through
`encoding/json`, so the body of a webhook delivery can be unmarshalled into
them.

Amounts are `float64` dollars, as Givebutter sends them. For exact
arithmetic, round to cents: `int64(math.Round(transaction.Amount * 100))`.

### Errors

A failure is one of these types, to be told apart with `errors.As`.

| Type | When |
| --- | --- |
| `*ConnectionError` | No answer: DNS, TLS, timeout. `Err` is the cause |
| `*APIError` | Any answer that is not a success; has `StatusCode`, `Message`, `Body`, `Header`. Every type below is one too |
| `*AuthenticationError` | 401 |
| `*AuthorizationError` | 403 |
| `*NotFoundError` | 404 |
| `*ConflictError` | 409, such as deleting a campaign that raised money |
| `*ValidationError` | 422; `Fields` maps fields to messages |
| `*RateLimitError` | 429 after the retries ran out |
| `*ClientError` | Any other 4xx, and each of the 4xx types above is one too |
| `*ServerError` | 5xx, after the retries ran out |

```go
_, err := client.Contacts.Create(ctx, givebutter.ContactCreateParams{PrimaryEmail: "not-an-email"})
var invalid *givebutter.ValidationError
if errors.As(err, &invalid) {
	invalid.Fields // map[primary_email:[The primary email must be a valid email address.]]
}
```

A call whose context was cancelled or timed out returns an error that
`errors.Is` matches to `context.Canceled` or `context.DeadlineExceeded`.

### Configuration

```go
client, err := givebutter.New(apiKey,
	givebutter.WithLogger(slog.Default()),
	givebutter.WithUserAgent("myapp/2"),
)
```

| Option | Default | |
| --- | --- | --- |
| `WithBaseURL` | `https://api.givebutter.com` | The versioned path is added per request |
| `WithMaxRetries` | 4 | On 429; a read also on 500, 502, 503 and 504 |
| `WithTimeout` | 60 seconds | For one attempt at a request |
| `WithConnectTimeout` | 15 seconds | For connecting, the TLS handshake included |
| `WithUserAgent` | `givebutter-go/VERSION` | |
| `WithLogger` | none | A `*slog.Logger` |
| `WithHTTPClient` | the library's own | Its timeouts and redirects are then yours |

A retry waits as long as `Retry-After` says, or 5 seconds more with each
retry when it says nothing, and never more than 2 minutes. A write (a POST,
PUT, PATCH or DELETE) is sent again only after a 429, which Givebutter
answers with before it has done anything. After a server error it is not:
Givebutter may have carried the write out before failing to answer, and a
transaction made through the API can be neither changed nor deleted, so the
error comes back to the caller, who can look for the record before trying
again. A client is safe to share
between goroutines.

The logger gets one line per request at debug level, with the method, the
path and query, the status and the time taken, and one per retry at warn
level. The key and the bodies are never logged. The query is, so a filter
such as an email address shows in the debug line.

### Things worth knowing about the API

- Creating a contact dedupes against existing emails and phone numbers and
  answers the existing contact, adding any tags sent to the ones it has;
  `ForceCreate: true` makes a new one anyway.
- On `Contacts.Update`, `Tags` replaces the whole set. Use `AddTags` to
  keep what the contact has. `Emails`, `Phones` and `Addresses` on an update
  are added to the contact; `RemoveEmails`, `RemovePhones` and
  `RemoveAddressIDs` take away. Givebutter wants the name on every update:
  `FirstName` and `LastName`, or `CompanyName` for a company.
- The tag endpoints (`AddTags`, `RemoveTags`, `SyncTags`) want at least one
  tag. To clear them all, update the contact with `Extra: map[string]any{"tags": []string{}}`.
- A contact's addresses come with their ids, which are what
  `RemoveAddressIDs` takes.
- A transaction needs a campaign (`CampaignCode`) and a contact
  (`ContactID`, or a name and email for Givebutter to match or create),
  and its `TransactedAt` must be in the past, strictly.
- `Transactions.Update` works only on transactions entered as offline
  payments in the dashboard. Everything created through the API, cash and
  deposited checks included, comes back `IsOffline: false` and answers
  422 "Only offline transactions can be updated via the public API". There
  is no way to delete a transaction through the API either, so a
  transaction created by mistake stays.
- `ExternalID` and `ExternalLabel` on a transaction create are stored
  and come back as an object (`ID`, `Label`, `ExternalID`, timestamps);
  they can't be changed afterwards.
- A transaction's `Amount` leaves out a fee the donor chose to cover: a
  gift of 15 with its fee covered reads `Amount` 15, `FeeCovered` 0.76,
  `Donated` 15. On a recurring plan `FeeCovered` is an amount too.
- A transaction's `PayoutID` is a number, while a payout's own `ID` is a
  string.
- A contact activity of type `note` keeps the note text in `Data["note"]`;
  `Subject` is accepted but not returned. Activities can be deleted.
- An event's times and a recurring plan's come without a time zone. They
  are in UTC, and are read so.
- The SSO endpoints answer an API key with 401.
- The documented rate limit is 500 requests a minute per key. The
  `X-RateLimit-Limit` header on the API's answers has read 200.

## Development

```sh
git clone https://github.com/siskiyouhumane/givebutter
cd givebutter
make check      # gofmt, go vet and the tests
```

The tests stand a local server in for the API (`net/http/httptest`);
nothing touches the network.

The library began as a Ruby gem extracted from
[giveluv](https://github.com/siskiyouhumane/giveluv), which syncs
Shelterluv people into Givebutter.

## License

MIT.
