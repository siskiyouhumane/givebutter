# frozen_string_literal: true

module Givebutter
  module Resources
    # Pledges: promised gifts and how far they are fulfilled. Read-only.
    class Pledges < Base
      PATH = "v1/pledges"

      def list(**params) = page_of(PATH, params, record: Pledge)
      def each(**params, &) = each_of(PATH, params, record: Pledge, &)
      def find(id) = one(path(PATH, id), record: Pledge)
    end
  end
end
