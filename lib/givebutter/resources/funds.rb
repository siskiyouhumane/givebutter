# frozen_string_literal: true

module Givebutter
  module Resources
    # Funds: what a gift is designated to.
    class Funds < Base
      PATH = "v1/funds"

      def list(**params) = page_of(PATH, params, record: Fund)
      def each(**params, &) = each_of(PATH, params, record: Fund, &)
      def find(id) = one(path(PATH, id), record: Fund)

      # `name` is required; `code` is optional.
      def create(**attributes) = super(PATH, attributes, record: Fund)
      def update(id, **attributes) = super(path(PATH, id), attributes, record: Fund)
      def delete(id) = destroy(path(PATH, id))
    end
  end
end
