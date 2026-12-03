# frozen_string_literal: true

module Givebutter
  module Resources
    # Contacts: the people and companies in the account.
    class Contacts < Base
      PATH = "v1/contacts"

      # One page, filtered. Filters take Ruby names: `type:` (individual or
      # company), `created_after:`, `created_before:`, `updated_after:`,
      # `updated_before:` (Times), `total_contributions_min:` and `_max:`,
      # `recurring_contributions_min:` and `_max:`, `tags:`, `email:`,
      # `primary_email:`, `first_name:`, `last_name:`, and `sort_by:` or
      # `sort_by_desc:` (name_or_company, primary_email, point_of_contact,
      # created_at, total_contributions, recurring_contributions or
      # last_donation_amount).
      def list(**params) = page_of(PATH, Params.camelize(params), record: Contact)

      # Every contact matching the filters, page after page.
      def each(**params, &) = each_of(PATH, Params.camelize(params), record: Contact, &)

      def find(id) = one(path(PATH, id), record: Contact)

      # Givebutter dedupes a new contact against existing emails and phone
      # numbers and answers the existing contact; `force_create: true` makes
      # a new one regardless. Phones and emails may be strings or hashes
      # with `value`, `type` and `is_primary`.
      def create(**attributes) = super(PATH, attributes, record: Contact)

      # Sends only the given fields. `tags` here replaces the whole set; use
      # add_tags to keep the ones a contact has. `emails`, `phones` and
      # `addresses` add to what the contact holds; `remove_emails`,
      # `remove_phones` and `remove_address_ids` take away.
      def update(id, **attributes) = super(path(PATH, id), attributes, record: Contact)

      # Archives the contact; restore brings it back.
      def delete(id) = destroy(path(PATH, id))
      def restore(id) = Contact.new(unwrap(http.patch(path(PATH, id, "restore"))))

      # Tags are matched by name and made when unknown. These three keep,
      # take away or replace: add_tags leaves the contact's other tags
      # alone, sync_tags removes any not listed.
      def add_tags(id, tags) = tag(id, "add", tags)
      def remove_tags(id, tags) = tag(id, "remove", tags)
      def sync_tags(id, tags) = tag(id, "sync", tags)

      def activities(contact_id) = ContactActivities.new(client, contact_id)

      private

      def tag(id, action, tags)
        Contact.new(unwrap(http.post(path(PATH, id, "tags", action), { tags: Array(tags) })))
      end
    end

    # The timeline of one contact: notes, calls, meetings and what Givebutter logs itself.
    class ContactActivities < Base
      def initialize(client, contact_id)
        super(client)
        @contact_id = contact_id
      end

      # `type:` narrows to one kind of activity (note, email, phone_call...).
      def list(**params) = page_of(scoped, params, record: ContactActivity)
      def each(**params, &) = each_of(scoped, params, record: ContactActivity, &)
      def find(id) = one(scoped(id), record: ContactActivity)

      # `type` is required: email, meeting, note, phone_call, sms,
      # completed_task or volunteer_activity. `note`, `subject`,
      # `occurred_at` and `timezone` are optional.
      def create(**attributes) = super(scoped, attributes, record: ContactActivity)
      def update(id, **attributes) = super(scoped(id), attributes, record: ContactActivity)
      def delete(id) = destroy(scoped(id))

      private

      def scoped(*parts) = path(Contacts::PATH, @contact_id, "activities", *parts)
    end
  end
end
