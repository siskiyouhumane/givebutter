# frozen_string_literal: true

require "test_helper"

module Givebutter
  class RecordTest < Minitest::Test
    def test_every_field_is_reachable_by_name_and_documented_ones_by_reader
      contact = Contact.new("id" => 7, "first_name" => "Pat", "something_new" => "kept")

      assert_equal 7, contact.id
      assert_equal "Pat", contact.first_name
      assert_equal "kept", contact["something_new"]
      assert_equal "kept", contact[:something_new]
      assert contact.key?("something_new")
      assert_nil contact.last_name
    end

    def test_times_are_parsed_and_unparseable_ones_handed_back
      contact = Contact.new("created_at" => "2024-01-02T03:04:05+00:00", "updated_at" => "yesterday",
                            "archived_at" => nil)

      assert_equal Time.utc(2024, 1, 2, 3, 4, 5), contact.created_at
      assert_equal "yesterday", contact.updated_at
      assert_nil contact.archived_at
      refute_predicate contact, :archived?
    end

    def test_flags_read_true_from_every_spelling_and_get_a_question_mark_form
      assert_predicate Contact.new("is_email_subscribed" => "1"), :email_subscribed?
      assert Contact.new("is_email_subscribed" => true).is_email_subscribed
      refute_predicate Contact.new("is_email_subscribed" => "false"), :email_subscribed?
      refute_predicate Contact.new("is_email_subscribed" => 0), :email_subscribed?
      assert_nil Contact.new({}).email_subscribed?
      assert_predicate Webhook.new("enabled" => true), :enabled?
    end

    def test_nested_objects_become_records
      contact = Contact.new("emails" => [{ "type" => "work", "value" => "p@example.com" }, "junk"],
                            "addresses" => [{ "address_1" => "12 Main St", "is_primary" => true }],
                            "point_of_contact" => { "first_name" => "Sam" }, "primary_address" => nil)

      assert_equal [ContactPoint.new("type" => "work", "value" => "p@example.com")], contact.emails
      assert_equal "12 Main St", contact.addresses.first.address_1
      assert_predicate contact.addresses.first, :primary?
      assert_equal "Sam", contact.point_of_contact.first_name
      assert_nil contact.primary_address
    end

    def test_tags_are_read_from_a_list_a_string_or_objects
      assert_equal %w[Foster Donor], Contact.new("tags" => %w[Foster Donor]).tags
      assert_equal %w[Foster Donor], Contact.new("tags" => "Foster, Donor").tags
      assert_equal %w[Foster], Contact.new("tags" => [{ "name" => "Foster" }, { "name" => "" }]).tags
      assert_empty Contact.new({}).tags
      assert Contact.new("tags" => ["Foster"]).tagged?("foster")
    end

    def test_contact_type_and_stats
      company = Contact.new("type" => "company", "stats" => { "total_contributions" => 10 })

      assert_predicate company, :company?
      refute_predicate company, :individual?
      assert_equal 10, company.total_contributions
      assert_nil Contact.new({}).recurring_contributions
    end

    def test_the_method_field_reads_as_a_field_and_still_answers_as_object_method_given_a_name
      transaction = Transaction.new("method" => "cash", "amount" => "25.00")

      assert_equal "cash", transaction.method
      assert_equal "25.00", transaction.method(:amount).call
      assert_nil Plan.new({}).method
    end

    def test_records_compare_by_class_and_content
      assert_equal Fund.new("id" => 1), Fund.new(id: 1)
      refute_equal Fund.new("id" => 1), Contact.new("id" => 1)
      assert_equal({ "id" => 1 }, Fund.new(id: 1).to_h)
      assert_equal "#<Givebutter::Fund id=1 code=nil name=nil>", Fund.new(id: 1).inspect
    end

    def test_campaign_settings_and_transactions_nest
      campaign = Campaign.new("settings" => [{ "name" => "theme_color", "value" => "#ff0000" }],
                              "event" => { "title" => "Gala", "start_at" => "2024-06-01T18:00:00Z" })
      transaction = Transaction.new("transactions" => [{ "id" => "sub", "amount" => 5 }],
                                    "dedication" => { "type" => "in_memory_of", "recipient" => { "name" => "Rex" } })

      assert_equal "#ff0000", campaign.setting(:theme_color)
      assert_nil campaign.setting("missing")
      assert_equal Time.utc(2024, 6, 1, 18), campaign.event.start_at
      assert_equal "sub", transaction.transactions.first.id
      assert_equal "Rex", transaction.dedication.recipient_name
    end
  end
end
