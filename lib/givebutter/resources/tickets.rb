# frozen_string_literal: true

module Givebutter
  module Resources
    # Tickets sold to events. Read-only.
    class Tickets < Base
      PATH = "v1/tickets"

      def list(**params) = page_of(PATH, params, record: Ticket)
      def each(**params, &) = each_of(PATH, params, record: Ticket, &)
      def find(id) = one(path(PATH, id), record: Ticket)
    end
  end
end
