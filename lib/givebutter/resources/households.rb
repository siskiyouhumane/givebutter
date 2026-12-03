# frozen_string_literal: true

module Givebutter
  module Resources
    # Households group contacts who live together.
    class Households < Base
      PATH = "v1/households"

      # One page. Filters: `head_contact_id:`, `contacts:`, `query:`,
      # `sort_by:`, `sort_by_desc:` and `page:`. Givebutter answers this
      # list without its usual envelope, so the page carries no totals.
      def list(**params) = page_of(PATH, Params.camelize(params), record: Household)

      # Every household. Without an envelope to say when the list ends, this
      # stops at the first empty page, or at a page that repeats the last.
      def each(**params, &block)
        return to_enum(:each, **params) unless block_given?

        seen = nil
        number = 1
        loop do
          page = list(**params, page: number)
          break if page.empty? || page.map(&:id) == seen

          page.each(&block)
          seen = page.map(&:id)
          number += 1
        end
      end

      def find(id) = one(path(PATH, id), record: Household)

      # `name` is required; `head_contact_id`, `note` and `envelope_name` are optional.
      def create(**attributes) = super(PATH, attributes, record: Household)
      def update(id, **attributes) = super(path(PATH, id), attributes, record: Household)
      def delete(id) = destroy(path(PATH, id))

      def contacts(household_id) = HouseholdContacts.new(client, household_id)
    end

    # The contacts in one household.
    class HouseholdContacts < Base
      def initialize(client, household_id)
        super(client)
        @household_id = household_id
      end

      def list(**params) = page_of(scoped, params, record: Contact)
      def each(**params, &) = each_of(scoped, params, record: Contact, &)
      def find(contact_id) = one(scoped(contact_id), record: Contact)

      # Both answer the household as it stands afterwards.
      def add(contact_id) = Household.new(unwrap(http.post(scoped, { contact_id: contact_id })))
      def remove(contact_id) = Household.new(unwrap(http.delete(scoped(contact_id))))

      private

      def scoped(*parts) = path(Households::PATH, @household_id, "contacts", *parts)
    end
  end
end
