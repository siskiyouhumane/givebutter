// Package givebutter is a client for the Givebutter API
// (https://docs.givebutter.com): campaigns, contacts, transactions, funds,
// households, recurring plans, pledges, tickets, payouts, messages, webhooks
// and the SSO account endpoints.
//
//	client, err := givebutter.New(os.Getenv("GIVEBUTTER_API_KEY"))
//	if err != nil {
//		return err
//	}
//
//	// One page, with Givebutter's totals.
//	page, err := client.Contacts.List(ctx, &givebutter.ContactListOptions{PerPage: 100, Type: givebutter.ContactTypeIndividual})
//
//	// Every record, fetched a page at a time as the loop reaches it.
//	for contact, err := range client.Contacts.All(ctx, nil) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(contact.PrimaryEmail)
//	}
//
//	// One record, and a write.
//	contact, err := client.Contacts.Find(ctx, 42)
//	_, err = client.Transactions.Create(ctx, givebutter.TransactionCreateParams{
//		ContactID: contact.ID, CampaignCode: "ABC123", Amount: 25,
//		Method: givebutter.MethodCash, TransactedAt: time.Now(),
//	})
//
// Each group of endpoints is a service on the [Client]: Contacts, Campaigns,
// Transactions and so on. A service's List answers one [Page], All walks
// every page, Find reads one record, and the writes are named for what they
// do. What hangs under one record is reached through it:
// client.Contacts.Activities(42), client.Campaigns.Members(7).
//
// A failure is one of the error types in this package, to be told apart with
// [errors.As]: [*NotFoundError], [*ValidationError] and the rest, each of
// which is also an [*APIError].
//
// A Client is safe for use by several goroutines at once.
package givebutter
