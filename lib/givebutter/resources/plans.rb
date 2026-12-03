# frozen_string_literal: true

module Givebutter
  module Resources
    # Recurring giving plans. Read-only.
    class Plans < Base
      PATH = "v1/plans"

      # `contacts:` narrows the list to contact ids.
      def list(**params) = page_of(PATH, params, record: Plan)
      def each(**params, &) = each_of(PATH, params, record: Plan, &)

      # The API lets `first_name`, `last_name`, `email` and `amount` ride
      # along with the plan id.
      def find(id, **params) = one(path(PATH, id), params, record: Plan)
    end
  end
end
