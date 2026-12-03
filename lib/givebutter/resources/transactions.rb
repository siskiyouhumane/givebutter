# frozen_string_literal: true

module Givebutter
  module Resources
    # Transactions: every gift, ticket sale and offline payment.
    class Transactions < Base
      PATH = "v1/transactions"

      # One page, filtered. Filters take Ruby names: `transacted_after:`,
      # `transacted_before:`, `created_after:`, `created_before:`,
      # `updated_after:`, `updated_before:`, `check_deposited_after:` and
      # `check_deposited_before:` (Times); `contacts:` (contact ids);
      # `method:`; `scope:` (all, benefiting or chapters); `sort_by:` or
      # `sort_by_desc:` (amount, transacted_at, created_at or contact_name).
      def list(**params) = page_of(PATH, Params.camelize(params), record: Transaction)

      # Every transaction matching the filters, page after page.
      def each(**params, &) = each_of(PATH, Params.camelize(params), record: Transaction, &)

      def find(id) = one(path(PATH, id), record: Transaction)

      # Records an offline transaction. `method`, `transacted_at` and
      # `amount` are required, and Givebutter wants a campaign: pass
      # `campaign_code`. The contact is `contact_id`, or a `first_name`,
      # `last_name` and `email` for Givebutter to match or create.
      def create(**attributes) = super(PATH, attributes, record: Transaction)

      def update(id, **attributes) = super(path(PATH, id), attributes, record: Transaction)
    end
  end
end
