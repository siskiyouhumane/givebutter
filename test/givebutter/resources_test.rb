# frozen_string_literal: true

require "test_helper"

module Givebutter
  # Every endpoint group: the paths and bodies sent, and the records answered.
  class ResourcesTest < Minitest::Test
    def test_list_asks_for_one_page_with_the_bearer_token_and_the_given_size
      stub_list("v1/contacts", [{ "id" => 1 }], query: { page: 1, per_page: 10 })

      page = client.contacts.list(page: 1, per_page: 10)

      assert_requested :get, "#{BASE}/v1/contacts", query: { "page" => "1", "per_page" => "10" },
                                                    headers: { "Authorization" => "Bearer gb-key" }
      assert_instance_of Page, page
      assert_equal [Contact.new("id" => 1)], page.to_a
    end

    def test_each_follows_the_next_link_at_the_largest_page_size_and_is_lazy
      stub_list("v1/contacts", [{ "id" => 1 }, { "id" => 2 }], query: { page: 1, per_page: 100 }, next_page: true)
      stub_list("v1/contacts", [{ "id" => 3 }], query: { page: 2, per_page: 100 }, page: 2, next_page: true)
      stub_list("v1/contacts", [{ "id" => 4 }], query: { page: 3, per_page: 100 }, page: 3)
      enumerator = client.contacts.each

      assert_not_requested :get, "#{BASE}/v1/contacts", query: hash_including({})
      assert_equal [1, 2, 3, 4], enumerator.map(&:id)
      assert_equal [1, 2], client.contacts.each.first(2).map(&:id)
      assert_not_requested :get, "#{BASE}/v1/contacts", query: hash_including("page" => "4")
    end

    def test_each_stops_on_an_empty_page_even_with_a_next_link
      stub_list("v1/funds", [], next_page: true)

      assert_empty client.funds.each.to_a
      assert_requested :get, "#{BASE}/v1/funds", query: hash_including({}), times: 1
    end

    def test_list_filters_are_written_as_the_api_spells_them
      stub_list("v1/contacts", [], query: { "createdAfter" => "2024-01-02T00:00:00Z", "sortBy" => "created_at",
                                            "type" => "company", "tags" => "Foster,Donor" })

      client.contacts.list(created_after: Time.utc(2024, 1, 2), sort_by: "created_at", type: "company",
                           tags: %w[Foster Donor])

      assert_requested :get, "#{BASE}/v1/contacts", query: { "createdAfter" => "2024-01-02T00:00:00Z",
                                                             "sortBy" => "created_at", "type" => "company",
                                                             "tags" => "Foster,Donor" }
    end

    def test_find_reads_one_record_with_or_without_a_data_envelope
      stub_request(:get, "#{BASE}/v1/contacts/42").to_return(json_response({ "data" => { "id" => 42 } }))
      stub_request(:get, "#{BASE}/v1/funds/F1").to_return(json_response({ "id" => "F1", "name" => "General" }))

      assert_equal 42, client.contacts.find(42).id
      assert_equal "General", client.funds.find("F1").name
    end

    def test_ids_are_made_safe_for_the_path
      stub_request(:get, "#{BASE}/v1/transactions/a%20b%3F").to_return(json_response({ "id" => "a b?" }))

      assert_equal "a b?", client.transactions.find("a b?").id
    end

    def test_a_missing_record_raises_not_found
      stub_request(:get, "#{BASE}/v1/contacts/9").to_return(json_response({ "message" => "No query results" },
                                                                          status: 404))

      assert_raises(NotFoundError) { client.contacts.find(9) }
    end

    def test_contacts_are_created_updated_archived_and_restored
      stub_request(:post, "#{BASE}/v1/contacts").to_return(json_response({ "id" => 77 }))
      stub_request(:put, "#{BASE}/v1/contacts/77").to_return(json_response({ "id" => 77, "first_name" => "Sam" }))
      stub_request(:delete, "#{BASE}/v1/contacts/77").to_return(status: 200, body: "")
      stub_request(:patch, "#{BASE}/v1/contacts/77/restore").to_return(json_response({ "data" => { "id" => 77 } }))

      created = client.contacts.create(first_name: "Pat", last_name: "Adopter", primary_email: "pat@example.com",
                                       tags: ["Foster"], emails: [{ value: "p@work.test", type: "work" }],
                                       force_create: true)
      updated = client.contacts.update(77, first_name: "Sam", phones: [{ value: "+15305550100", is_primary: true }])

      assert_equal 77, created.id
      assert_equal "Sam", updated.first_name
      assert_nil client.contacts.delete(77)
      assert_equal 77, client.contacts.restore(77).id
      assert_requested :post, "#{BASE}/v1/contacts", body: {
        first_name: "Pat", last_name: "Adopter", primary_email: "pat@example.com", tags: ["Foster"],
        emails: [{ value: "p@work.test", type: "work" }], force_create: true
      }
      assert_requested :put, "#{BASE}/v1/contacts/77", body: { first_name: "Sam",
                                                               phones: [{ value: "+15305550100", is_primary: true }] }
    end

    def test_tags_are_added_removed_and_synced_through_their_own_endpoints
      %w[add remove sync].each do |action|
        stub_request(:post, "#{BASE}/v1/contacts/42/tags/#{action}")
          .to_return(json_response({ "id" => 42, "tags" => ["Foster"] }))
      end

      assert_equal ["Foster"], client.contacts.add_tags(42, %w[Foster Donor]).tags
      client.contacts.remove_tags(42, "Donor")
      client.contacts.sync_tags(42, ["Foster"])

      assert_requested :post, "#{BASE}/v1/contacts/42/tags/add", body: { tags: %w[Foster Donor] }
      assert_requested :post, "#{BASE}/v1/contacts/42/tags/remove", body: { tags: ["Donor"] }
      assert_requested :post, "#{BASE}/v1/contacts/42/tags/sync", body: { tags: ["Foster"] }
    end

    def test_a_rejected_contact_raises_a_validation_error_with_givebutters_message
      stub_request(:post, "#{BASE}/v1/contacts")
        .to_return(json_response({ "message" => "The name is required.", "errors" => { "first_name" => ["req"] } },
                                 status: 422))

      error = assert_raises(ValidationError) { client.contacts.create(primary_email: "x@example.com") }

      assert_equal 422, error.status
      assert_includes error.message, "The name is required."
      assert_equal ["req"], error.errors["first_name"]
    end

    def test_a_record_with_its_own_data_field_is_not_mistaken_for_an_envelope
      stub_request(:post, "#{BASE}/v1/contacts/42/activities")
        .to_return(json_response({ "id" => 9, "type" => "note", "data" => { "note" => "Called back" } }))

      activity = client.contacts.activities(42).create(type: "note", note: "Called back")

      assert_equal 9, activity.id
      assert_equal({ "note" => "Called back" }, activity.data)
    end

    def test_a_blank_id_is_refused_rather_than_sent
      assert_raises(ArgumentError) { client.contacts.find("") }
      assert_raises(ArgumentError) { client.contacts.activities(42).delete(nil) }
    end

    def test_contact_activities_are_scoped_to_their_contact
      stub_list("v1/contacts/42/activities", [{ "id" => 1, "type" => "note" }], query: { type: "note" })
      stub_request(:post, "#{BASE}/v1/contacts/42/activities").to_return(json_response({ "id" => 2 }))
      stub_request(:get, "#{BASE}/v1/contacts/42/activities/2").to_return(json_response({ "id" => 2 }))
      stub_request(:put, "#{BASE}/v1/contacts/42/activities/2").to_return(json_response({ "id" => 2 }))
      stub_request(:delete, "#{BASE}/v1/contacts/42/activities/2").to_return(status: 204, body: "")
      activities = client.contacts.activities(42)

      assert_equal ["note"], activities.list(type: "note").map(&:type)
      assert_equal 2, activities.create(type: "note", note: "Called back").id
      assert_equal 2, activities.find(2).id
      assert_equal 2, activities.update(2, note: "Edited").id
      assert_nil activities.delete(2)
      assert_requested :post, "#{BASE}/v1/contacts/42/activities", body: { type: "note", note: "Called back" }
    end

    def test_transactions_are_listed_with_filters_created_and_updated
      stub_list("v1/transactions", [{ "id" => "t1", "internal_note" => "x" }],
                query: { "transactedAfter" => "2024-01-01T00:00:00Z", "scope" => "all", "contacts" => "1,2" })
      stub_request(:post, "#{BASE}/v1/transactions").to_return(json_response({ "data" => { "id" => "t2" } }))
      stub_request(:put, "#{BASE}/v1/transactions/t2").to_return(json_response({ "id" => "t2" }))
      at = Time.new(2026, 12, 1, 20, 0, 37, "-08:00")

      listed = client.transactions.list(transacted_after: Time.utc(2024), scope: "all", contacts: [1, 2])
      created = client.transactions.create(contact_id: 42, campaign_code: "YBLI3G", amount: 25.0, method: "card",
                                           transacted_at: at.getutc.iso8601, internal_note: "Mightycause #1")

      assert_equal ["t1"], listed.map(&:id)
      assert_equal "t2", created.id
      assert_equal "t2", client.transactions.update("t2", internal_note: "edited").id
      assert_requested :post, "#{BASE}/v1/transactions", body: {
        contact_id: 42, campaign_code: "YBLI3G", amount: 25.0, method: "card", transacted_at: "2026-12-02T04:00:37Z",
        internal_note: "Mightycause #1"
      }
    end

    def test_campaigns_have_full_crud
      stub_list("v1/campaigns", [{ "id" => 1, "code" => "ABC" }], query: { public: "true" })
      stub_request(:post, "#{BASE}/v1/campaigns").to_return(json_response({ "id" => 2 }))
      stub_request(:get, "#{BASE}/v1/campaigns/2").to_return(json_response({ "id" => 2 }))
      stub_request(:put, "#{BASE}/v1/campaigns/2").to_return(json_response({ "id" => 2, "title" => "New" }))
      stub_request(:delete, "#{BASE}/v1/campaigns/2").to_return(status: 200, body: "")
      campaigns = client.campaigns

      assert_equal ["ABC"], campaigns.list(public: true).map(&:code)
      assert_equal 2, campaigns.create(type: "general", title: "Spring").id
      assert_equal 2, campaigns.find(2).id
      assert_equal "New", campaigns.update(2, title: "New").title
      assert_nil campaigns.delete(2)
      assert_requested :post, "#{BASE}/v1/campaigns", body: { type: "general", title: "Spring" }
    end

    def test_campaign_members_and_teams_are_read_and_removed
      stub_list("v1/campaigns/2/members", [{ "id" => 5 }])
      stub_request(:get, "#{BASE}/v1/campaigns/2/members/5").to_return(json_response({ "id" => 5 }))
      stub_request(:delete, "#{BASE}/v1/campaigns/2/members/5").to_return(json_response({}))
      stub_list("v1/campaigns/2/teams", [{ "id" => 6 }])
      stub_request(:get, "#{BASE}/v1/campaigns/2/teams/6").to_return(json_response({ "id" => 6 }))
      stub_request(:delete, "#{BASE}/v1/campaigns/2/teams/6").to_return(status: 200, body: "")
      campaigns = client.campaigns

      assert_equal [5], campaigns.members(2).list.map(&:id)
      assert_equal 5, campaigns.members(2).find(5).id
      assert_nil campaigns.members(2).delete(5)
      assert_equal [6], campaigns.teams(2).each.map(&:id)
      assert_equal 6, campaigns.teams(2).find(6).id
      assert_nil campaigns.teams(2).delete(6)
    end

    def test_campaign_ticket_types_are_listed_created_and_found
      stub_list("v1/campaigns/2/items/tickets", [{ "id" => 7 }])
      stub_request(:post, "#{BASE}/v1/campaigns/2/items/tickets").to_return(json_response({ "id" => 8 }))
      stub_request(:get, "#{BASE}/v1/campaigns/2/items/tickets/8").to_return(json_response({ "id" => 8 }))
      tickets = client.campaigns.tickets(2)

      assert_equal [7], tickets.list.map(&:id)
      assert_equal 8, tickets.create(name: "GA", price: 25).id
      assert_equal 8, tickets.find(8).id
      assert_requested :post, "#{BASE}/v1/campaigns/2/items/tickets", body: { name: "GA", price: 25 }
    end

    def test_discount_codes
      stub_list("v1/campaigns/2/discount-codes", [{ "id" => 1, "code" => "HALF" }])
      stub_request(:post, "#{BASE}/v1/campaigns/2/discount-codes").to_return(json_response({ "id" => 3 }))
      stub_request(:get, "#{BASE}/v1/campaigns/2/discount-codes/3").to_return(json_response({ "id" => 3 }))
      stub_request(:put, "#{BASE}/v1/campaigns/2/discount-codes/3").to_return(json_response({ "id" => 3 }))
      stub_request(:delete, "#{BASE}/v1/campaigns/2/discount-codes/3").to_return(status: 204, body: "")
      codes = client.campaigns.discount_codes(2)

      assert_equal ["HALF"], codes.list.map(&:code)
      assert_equal 3, codes.create(code: "HALF", type: "percentage", amount: 50, active: true).id
      assert_equal 3, codes.find(3).id
      assert_equal 3, codes.update(3, amount: 40).id
      assert_nil codes.delete(3)
    end

    def test_a_campaign_that_raised_money_cannot_be_deleted
      body = { "error" => { "message" => "This campaign has already raised money, and can not be deleted." } }
      stub_request(:delete, "#{BASE}/v1/campaigns/2").to_return(json_response(body, status: 409))

      error = assert_raises(ConflictError) { client.campaigns.delete(2) }

      assert_includes error.message, "already raised money"
    end

    def test_funds_have_full_crud
      stub_list("v1/funds", [{ "id" => "F1" }])
      stub_request(:post, "#{BASE}/v1/funds").to_return(json_response({ "id" => "F2" }))
      stub_request(:put, "#{BASE}/v1/funds/F2").to_return(json_response({ "id" => "F2", "name" => "Vet" }))
      stub_request(:delete, "#{BASE}/v1/funds/F2").to_return(status: 200, body: "")

      assert_equal ["F1"], client.funds.list.map(&:id)
      assert_equal "F2", client.funds.create(name: "Vet care", code: "VET").id
      assert_equal "Vet", client.funds.update("F2", name: "Vet").name
      assert_nil client.funds.delete("F2")
      assert_requested :post, "#{BASE}/v1/funds", body: { name: "Vet care", code: "VET" }
    end

    def test_households_come_as_a_bare_list_and_each_pages_until_empty
      stub_request(:get, "#{BASE}/v1/households").with(query: { "page" => "1", "headContactId" => "9" })
                                                 .to_return(json_response([{ "id" => 1 }, { "id" => 2 }]))
      stub_request(:get, "#{BASE}/v1/households").with(query: { "page" => "2", "headContactId" => "9" })
                                                 .to_return(json_response([{ "id" => 3 }]))
      stub_request(:get, "#{BASE}/v1/households").with(query: { "page" => "3", "headContactId" => "9" })
                                                 .to_return(json_response([]))

      assert_equal [1, 2], client.households.list(head_contact_id: 9, page: 1).map(&:id)
      assert_equal [1, 2, 3], client.households.each(head_contact_id: 9).map(&:id)
    end

    def test_households_each_stops_when_a_page_repeats
      stub_request(:get, "#{BASE}/v1/households").with(query: hash_including({}))
                                                 .to_return(json_response([{ "id" => 1 }]))

      assert_equal [1], client.households.each.map(&:id)
      assert_requested :get, "#{BASE}/v1/households", query: hash_including({}), times: 2
    end

    def test_households_have_full_crud
      stub_request(:post, "#{BASE}/v1/households").to_return(json_response({ "id" => 4, "name" => "Adopters" }))
      stub_request(:get, "#{BASE}/v1/households/4")
        .to_return(json_response({ "id" => 4, "contacts" => [{ "id" => 42 }] }))
      stub_request(:put, "#{BASE}/v1/households/4").to_return(json_response({ "id" => 4 }))
      stub_request(:delete, "#{BASE}/v1/households/4").to_return(status: 204, body: "")

      assert_equal "Adopters", client.households.create(name: "Adopters", head_contact_id: 42).name
      assert_equal [42], client.households.find(4).contacts.map(&:id)
      assert_equal 4, client.households.update(4, note: "x").id
      assert_nil client.households.delete(4)
      assert_requested :post, "#{BASE}/v1/households", body: { name: "Adopters", head_contact_id: 42 }
    end

    def test_household_contacts_are_listed_added_and_removed
      stub_list("v1/households/4/contacts", [{ "id" => 42 }])
      stub_request(:post, "#{BASE}/v1/households/4/contacts").to_return(json_response({ "id" => 4 }))
      stub_request(:get, "#{BASE}/v1/households/4/contacts/42").to_return(json_response({ "id" => 42 }))
      stub_request(:delete, "#{BASE}/v1/households/4/contacts/42").to_return(json_response({ "id" => 4 }))
      contacts = client.households.contacts(4)

      assert_equal [42], contacts.list.map(&:id)
      assert_instance_of Household, contacts.add(42)
      assert_equal 42, contacts.find(42).id
      assert_instance_of Household, contacts.remove(42)
      assert_requested :post, "#{BASE}/v1/households/4/contacts", body: { contact_id: 42 }
    end

    def test_read_only_lists_messages_payouts_pledges_plans_and_tickets
      { "messages" => Message, "payouts" => Payout, "pledges" => Pledge, "plans" => Plan, "tickets" => Ticket }
        .each do |name, record|
        stub_list("v1/#{name}", [{ "id" => "a" }])
        stub_request(:get, "#{BASE}/v1/#{name}/a").with(query: hash_including({}))
                                                  .to_return(json_response({ "id" => "a" }))
        resource = client.public_send(name)

        assert_equal [record.new("id" => "a")], resource.list.to_a
        assert_equal [record.new("id" => "a")], resource.each.to_a
        assert_equal record.new("id" => "a"), resource.find("a")
      end
    end

    def test_a_plan_can_be_found_with_the_donors_details_and_plans_filtered_by_contact
      stub_request(:get, "#{BASE}/v1/plans/p1").with(query: { "email" => "pat@example.com" })
                                               .to_return(json_response({ "id" => "p1" }))
      stub_list("v1/plans", [], query: { contacts: "42" })

      assert_equal "p1", client.plans.find("p1", email: "pat@example.com").id
      assert_empty client.plans.list(contacts: 42).to_a
    end

    def test_webhooks_have_full_crud
      stub_list("v1/webhooks", [{ "id" => "w1" }])
      stub_request(:post, "#{BASE}/v1/webhooks").to_return(json_response({ "id" => "w2", "enabled" => true }))
      stub_request(:get, "#{BASE}/v1/webhooks/w2").to_return(json_response({ "id" => "w2" }))
      stub_request(:put, "#{BASE}/v1/webhooks/w2").to_return(json_response({ "id" => "w2" }))
      stub_request(:delete, "#{BASE}/v1/webhooks/w2").to_return(status: 200, body: "")
      hook = { url: "https://example.test/hook", events: ["contact.created"] }

      assert_equal ["w1"], client.webhooks.list.map(&:id)
      assert_predicate client.webhooks.create(**hook), :enabled?
      assert_equal "w2", client.webhooks.find("w2").id
      assert_equal "w2", client.webhooks.update("w2", **hook).id
      assert_nil client.webhooks.delete("w2")
      assert_requested :post, "#{BASE}/v1/webhooks", body: hook
    end

    def test_webhook_activities_are_read
      stub_list("v1/webhooks/w2/activities", [{ "id" => "a1", "event" => "contact.created" }])
      stub_request(:get, "#{BASE}/v1/webhooks/w2/activities/a1").to_return(json_response({ "id" => "a1" }))

      assert_equal ["contact.created"], client.webhooks.activities("w2").list.map(&:event)
      assert_equal "a1", client.webhooks.activities("w2").find("a1").id
      assert_includes Resources::Webhooks::EVENTS, "transaction.succeeded"
    end

    def test_sso_endpoints_live_under_their_own_prefix
      stub_request(:get, "#{BASE}/sso/v1/account").to_return(json_response({ "id" => 1, "name" => "Shelter" }))
      stub_request(:get, "#{BASE}/sso/v1/campaigns/3").to_return(json_response({ "id" => 3 }))

      assert_equal "Shelter", client.sso.account.name
      assert_equal 3, client.sso.campaign(3).id
    end

    def test_raw_requests_are_available_for_anything_else
      stub_request(:get, "#{BASE}/v1/new-thing").with(query: { "a" => "1" }).to_return(json_response({ "x" => 1 }))
      stub_request(:post, "#{BASE}/v1/new-thing").to_return(json_response({ "x" => 2 }))

      assert_equal({ "x" => 1 }, client.get("v1/new-thing", a: 1))
      assert_equal({ "x" => 2 }, client.post("v1/new-thing", { y: 1 }))
    end

    def test_a_custom_base_url_is_used
      stub_request(:get, "https://gb.example.test/api/v1/funds").with(query: hash_including({}))
                                                                .to_return(json_response(envelope([])))

      Client.new(api_key: "k", base_url: "https://gb.example.test/api").funds.list

      assert_requested :get, "https://gb.example.test/api/v1/funds", query: hash_including({})
    end
  end
end
