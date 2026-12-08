# givebutter

A Ruby client for the [Givebutter](https://givebutter.com) API. It covers
every endpoint in [Givebutter's API reference](https://docs.givebutter.com/api-reference/authentication):
campaigns, contacts, transactions, funds, households, recurring plans,
pledges, tickets, payouts, messages, webhooks and the SSO account endpoints.

> Built and maintained by the [Siskiyou Humane Society](https://siskiyouhumane.org),
> a nonprofit animal shelter in Siskiyou County, California. If this gem is useful
> to you, please consider [making a donation](https://siskiyouhumane.org/support/donate)
> to help the animals in our care.

- No dependencies beyond Ruby's standard library (`net/http` and `json`).
- Pagination handled for you: `list` gives one page, `each` walks them all.
- Waits out rate limits (`429`, honouring `Retry-After`) and passing server
  errors, with a capped back-off, before giving up.
- Typed records with readers for every documented field, times as `Time`,
  flags as booleans, and the raw hash underneath.
- One error class per failure, so callers can tell a bad key from a
  validation problem.

## Install

Requires Ruby 3.2 or newer.

```sh
gem install givebutter
```

Or in a `Gemfile`:

```ruby
gem "givebutter"
```

## Use

```ruby
require "givebutter"

client = Givebutter::Client.new(api_key: ENV.fetch("GIVEBUTTER_API_KEY"))

# One page (Givebutter's default is 20 records, up to 100)
page = client.contacts.list(per_page: 100, type: "individual")
page.each { |contact| puts contact.primary_email }
page.total        # => 1234
page.next_page    # => the following Page, or nil

# Every record, page after page, lazily
client.contacts.each(created_after: Time.utc(2026, 1, 1)) do |contact|
  puts "#{contact.first_name} #{contact.last_name}: #{contact.tags.join(', ')}"
end
client.transactions.each.first(10)

# One record
contact = client.contacts.find(42)
contact.emails.map(&:value)
contact.addresses.first.city
contact.email_subscribed?        # flags get a ? form
contact["anything_new"]          # every field the API sent, by name
contact.to_h

# Writes take the API's field names as keywords
contact = client.contacts.create(first_name: "Pat", last_name: "Adopter", primary_email: "pat@example.com",
                                 tags: ["Adopter"], email_subscription: true)
client.contacts.update(contact.id, phones: [{ value: "+15305550100", is_primary: true }])
client.contacts.add_tags(contact.id, %w[Foster Volunteer])     # keeps the others
client.contacts.sync_tags(contact.id, ["Adopter"])             # replaces them all

client.transactions.create(contact_id: contact.id, campaign_code: "ABC123", amount: "25.00",
                           method: "cash", transacted_at: Time.now.utc.iso8601, internal_note: "Gala")
```

API keys come from the Givebutter dashboard under Settings, Integrations,
API Keys.

### Endpoints

| `client.`  | Methods |
| --- | --- |
| `campaigns` | `list`, `each`, `find`, `create`, `update`, `delete`; `members(id)`, `teams(id)`: `list`, `each`, `find`, `delete`; `tickets(id)`: `list`, `each`, `find`, `create`; `discount_codes(id)`: `list`, `each`, `find`, `create`, `update`, `delete` |
| `contacts` | `list`, `each`, `find`, `create`, `update`, `delete` (archives), `restore`, `add_tags`, `remove_tags`, `sync_tags`; `activities(id)`: `list`, `each`, `find`, `create`, `update`, `delete` |
| `transactions` | `list`, `each`, `find`, `create`, `update` |
| `funds` | `list`, `each`, `find`, `create`, `update`, `delete` |
| `households` | `list`, `each`, `find`, `create`, `update`, `delete`; `contacts(id)`: `list`, `each`, `find`, `add`, `remove` |
| `plans` | `list`, `each`, `find` |
| `pledges`, `tickets`, `payouts`, `messages` | `list`, `each`, `find` |
| `webhooks` | `list`, `each`, `find`, `create`, `update`, `delete`; `activities(id)`: `list`, `each`, `find` |
| `sso` | `account`, `campaign(id)` |

List filters take Ruby-style names and are sent as Givebutter spells them:
`created_after:` becomes `createdAfter`. Times may be given as `Time`
objects; lists (such as `contacts:` or `tags:`) as arrays.

For an endpoint the gem doesn't know yet, `client.get`, `post`, `put`,
`patch` and `delete` take a path relative to the API host (`"v1/contacts"`)
and answer the parsed JSON.

### Pages

`list` answers a `Givebutter::Page`: enumerable over its records, with
`next_page?`, `next_page`, `total`, `current_page`, `last_page` and
`per_page` from Givebutter's `meta`, and `links` as sent. Households are the
one list Givebutter sends without that envelope, so their pages carry no
totals and `each` stops at the first empty page.

### Errors

Everything raised on purpose is a `Givebutter::Error`.

| Class | When |
| --- | --- |
| `ConnectionError` | No answer: DNS, TLS, timeout |
| `APIError` | Any non-success response; has `status`, `body`, `headers` |
| `AuthenticationError` | 401 |
| `AuthorizationError` | 403 |
| `NotFoundError` | 404 |
| `ConflictError` | 409, such as deleting a campaign that raised money |
| `ValidationError` | 422; `errors` maps fields to messages |
| `RateLimitError` | 429 after the retries ran out |
| `ServerError` | 5xx after the retries ran out |
| `ClientError` | Any other 4xx (and the parent of the 4xx classes above) |

```ruby
begin
  client.contacts.create(primary_email: "not-an-email")
rescue Givebutter::ValidationError => e
  e.errors # => { "primary_email" => ["The primary email must be a valid email address."] }
end
```

### Configuration

Pass everything to `Client.new`, or set it once and use the shared client:

```ruby
# config/initializers/givebutter.rb
Givebutter.configure do |config|
  config.api_key = ENV.fetch("GIVEBUTTER_API_KEY")
  config.logger = Rails.logger          # optional
end

Givebutter.client.contacts.each { |contact| ... }   # the shared client, built from the configuration
Givebutter::Client.new(user_agent: "x")           # a client taking the rest from the configuration
```

| Setting | Default | |
| --- | --- | --- |
| `api_key` | none | Required, here or on `Client.new` |
| `base_url` | `https://api.givebutter.com` | The versioned path is added per request |
| `max_retries` | 4 | On 429 and 5xx |
| `open_timeout`, `read_timeout` | 15, 60 | Seconds |
| `user_agent` | `givebutter-ruby/VERSION` | |
| `logger` | none | A `Logger` (or anything with `debug` and `warn`) |

The logger gets one line per request at debug level (`GET /...path 200 (0.21s)`)
and one per retry at warn level. The key and the bodies are never logged.
`Givebutter.reset!` forgets the configuration and the shared client, which tests
may want.

### Things worth knowing about the API

- Creating a contact dedupes against existing emails and phone numbers and
  answers the existing contact; `force_create: true` makes a new one anyway.
- On `contacts.update`, `tags` replaces the whole set. Use `add_tags` to
  keep what the contact has. `emails`, `phones` and `addresses` on an update
  are added to the contact; `remove_emails`, `remove_phones` and
  `remove_address_ids` take away.
- Givebutter returns a contact's own addresses without ids, so there is no
  way to name one for `remove_address_ids` from the API alone.
- A transaction needs a campaign (`campaign_code`) and a contact
  (`contact_id`, or a name and email for Givebutter to match or create),
  and its `transacted_at` must be in the past, strictly.
- `transactions.update` works only on transactions entered as offline
  payments in the dashboard. Everything created through the API, cash and
  deposited checks included, comes back `is_offline: false` and answers
  422 "Only offline transactions can be updated via the public API". There
  is no way to delete a transaction through the API either, so a
  transaction created by mistake stays.
- `external_id` and `external_label` on a transaction create are stored
  and come back as an object (`id`, `label`, `external_id`, timestamps);
  they can't be changed afterwards.
- A contact activity of type `note` keeps the note text in `data.note`;
  `subject` is accepted but not returned. Activities can be deleted.
- The rate limit is 500 requests a minute per key.

## Development

```sh
git clone https://github.com/siskiyouhumane/givebutter
cd givebutter
bundle install
bundle exec rake      # tests and RuboCop
```

The tests stub the API with WebMock; nothing touches the network.

Extracted from [giveluv](https://github.com/siskiyouhumane/giveluv), which
syncs Shelterluv people into Givebutter and uses this gem to do it.

## License

MIT.
