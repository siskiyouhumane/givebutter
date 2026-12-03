# frozen_string_literal: true

module Givebutter
  module Resources
    # Payouts to the account's bank. Read-only.
    class Payouts < Base
      PATH = "v1/payouts"

      def list(**params) = page_of(PATH, params, record: Payout)
      def each(**params, &) = each_of(PATH, params, record: Payout, &)
      def find(id) = one(path(PATH, id), record: Payout)
    end
  end
end
