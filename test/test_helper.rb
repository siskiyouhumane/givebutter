# frozen_string_literal: true

$LOAD_PATH.unshift File.expand_path("../lib", __dir__)

require "givebutter"

require "json"
require "logger"
require "stringio"
require "minitest/autorun"
require "webmock/minitest"

WebMock.disable_net_connect!

module Givebutter
  module TestSupport
    BASE = "https://api.givebutter.com"

    def client = @client ||= Client.new(api_key: "gb-key", sleeper: ->(_) {})

    def json_response(body, status: 200, headers: {})
      { status: status, body: JSON.generate(body), headers: { "Content-Type" => "application/json" }.merge(headers) }
    end

    # Givebutter's list envelope, with a next link when more pages follow.
    def envelope(records, page: 1, next_page: false, path: "v1/contacts")
      { "data" => records,
        "links" => { "first" => "#{BASE}/#{path}?page=1", "prev" => nil,
                     "next" => next_page ? "#{BASE}/#{path}?page=#{page + 1}" : nil },
        "meta" => { "current_page" => page, "per_page" => records.size, "total" => records.size } }
    end

    def stub_list(path, records, query: {}, page: 1, next_page: false)
      stub_request(:get, "#{BASE}/#{path}").with(query: hash_including(query.transform_values(&:to_s)))
                                           .to_return(json_response(envelope(records, page: page, next_page: next_page,
                                                                                      path: path)))
    end
  end
end

module Minitest
  class Test
    include Givebutter::TestSupport
  end
end
