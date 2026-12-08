# frozen_string_literal: true

module Givebutter
  module Resources
    # What every group of endpoints shares: one page or every record of a
    # list, one record, and the writes, each answered as typed records.
    class Base
      # The most records Givebutter puts on a page; `each` asks for this
      # many so a long list takes as few requests as it can.
      MAX_PER_PAGE = 100

      # What may pass into a path as it is: letters, digits and the
      # punctuation of our own segments. Anything else in an id is encoded.
      LITERAL = %r{\A[A-Za-z0-9_./-]+\z}
      UNSAFE = /[^A-Za-z0-9_.~-]/

      def initialize(client)
        @client = client
      end

      protected

      attr_reader :client

      def http = client.http

      # One page of `path`, as a Page whose `next_page` fetches the one after.
      # Keys are made strings first, so `page:` and "page" can't both reach
      # the query.
      def page_of(path, params, record:)
        params = params.transform_keys(&:to_s)
        page = Integer(params.fetch("page", 1))
        Page.from(http.get(path, params), record: record) do
          page_of(path, params.merge("page" => page + 1), record: record)
        end
      end

      # Every record of `path`, page after page, lazily. Without a block,
      # an Enumerator.
      def each_of(path, params, record:, &block)
        return to_enum(:each_of, path, params, record: record) unless block_given?

        params = { "page" => 1, "per_page" => MAX_PER_PAGE }.merge(params.transform_keys(&:to_s))
        page = page_of(path, params, record: record)
        loop do
          page.each(&block)
          break if page.empty? || !page.next_page?

          page = page.next_page
        end
      end

      def one(path, params = {}, record:)
        record.new(unwrap(http.get(path, params)))
      end

      def create(path, body, record:)
        record.new(unwrap(http.post(path, body)))
      end

      def update(path, body, record:)
        record.new(unwrap(http.put(path, body)))
      end

      # Deletes answer nothing on success.
      def destroy(path)
        http.delete(path)
        nil
      end

      # Single records sometimes come wrapped in a "data" envelope, which
      # holds nothing but data, links and meta. A record of its own with a
      # "data" field, as a contact activity has, is left whole.
      def unwrap(body)
        return body unless body.is_a?(Hash) && body["data"].is_a?(Hash)

        (body.keys - ENVELOPE).empty? ? body["data"] : body
      end

      ENVELOPE = %w[data links meta].freeze

      # A path from literal segments ("v1/contacts", "activities") and ids.
      # An id with anything unusual in it is percent-encoded; a blank one
      # is refused, since the path without it would name something else.
      def path(*parts)
        parts.map do |part|
          text = part.to_s
          raise ArgumentError, "a blank id can't go in a path (#{parts.inspect})" if text.strip.empty?

          text.match?(LITERAL) ? text : percent_encode(text)
        end.join("/")
      end

      # Every byte outside the unreserved set, as %XX.
      def percent_encode(text)
        text.b.gsub(UNSAFE) { |byte| format("%%%02X", byte.ord) }
      end
    end
  end
end
