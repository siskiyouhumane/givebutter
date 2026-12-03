# frozen_string_literal: true

module Givebutter
  module Resources
    # Messages sent from Givebutter Engage. Read-only.
    class Messages < Base
      PATH = "v1/messages"

      def list(**params) = page_of(PATH, params, record: Message)
      def each(**params, &) = each_of(PATH, params, record: Message, &)
      def find(id) = one(path(PATH, id), record: Message)
    end
  end
end
