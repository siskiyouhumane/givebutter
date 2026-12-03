# frozen_string_literal: true

module Givebutter
  # One page of a list: the records, Givebutter's `links` and `meta`, and
  # the way to the next page. Enumerate it for the records on this page, or
  # ask the resource's `each` to walk every page.
  class Page
    include Enumerable

    attr_reader :data, :links, :meta

    # Builds a page from a response body: Givebutter's envelope of `data`,
    # `links` and `meta`, or, as households come, a bare list. The block
    # fetches the following page.
    def self.from(body, record:, &fetch)
      records = (body.is_a?(Hash) ? Array(body["data"]) : Array(body)).grep(Hash).map { |item| record.new(item) }
      envelope = body.is_a?(Hash) ? body : {}
      new(records, links: envelope["links"] || {}, meta: envelope["meta"] || {}, &fetch)
    end

    def initialize(data, links: {}, meta: {}, &fetch)
      @data = data.freeze
      @links = links
      @meta = meta
      @fetch = fetch
    end

    def each(&) = data.each(&)
    def size = data.size
    def empty? = data.empty?

    # Whether Givebutter says another page follows.
    def next_page?
      return !links["next"].nil? if links.key?("next")

      !last_page.nil? && !current_page.nil? && current_page < last_page
    end

    # The following page, fetched now; nil after the last.
    def next_page
      next_page? && @fetch ? @fetch.call : nil
    end

    def total = meta["total"]
    def current_page = meta["current_page"]
    def last_page = meta["last_page"]
    def per_page = meta["per_page"]
  end
end
