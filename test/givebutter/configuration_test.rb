# frozen_string_literal: true

require "test_helper"

module Givebutter
  class ConfigurationTest < Minitest::Test
    def teardown
      Givebutter.reset!
    end

    def test_a_client_needs_a_key_from_somewhere
      error = assert_raises(ArgumentError) { Client.new }

      assert_includes error.message, "Givebutter needs an API key"
      assert_raises(ArgumentError) { Client.new(api_key: " ") }
    end

    def test_configure_sets_the_defaults_every_client_starts_from
      stub_request(:get, "https://gb.example.test/v1/funds/1").with(headers: { "Authorization" => "Bearer cfg-key",
                                                                               "User-Agent" => "app/1" })
                                                              .to_return(json_response({ "id" => 1 }))

      Givebutter.configure do |config|
        config.api_key = "cfg-key"
        config.base_url = "https://gb.example.test"
        config.user_agent = "app/1"
      end

      assert_equal 1, Client.new.funds.find(1).id
      assert_equal "cfg-key", Givebutter.configuration.api_key
    end

    def test_arguments_override_the_configuration
      Givebutter.configure { |config| config.api_key = "cfg-key" }
      stub_request(:get, "#{BASE}/v1/funds/1").with(headers: { "Authorization" => "Bearer own-key" })
                                              .to_return(json_response({ "id" => 1 }))

      assert_equal 1, Client.new(api_key: "own-key").funds.find(1).id
    end

    def test_the_shared_client_is_kept_until_reconfigured
      Givebutter.configure { |config| config.api_key = "k" }
      first = Givebutter.client

      assert_same first, Givebutter.client
      Givebutter.configure { |config| config.api_key = "k2" }

      refute_same first, Givebutter.client
    end

    def test_a_logger_sees_each_request_and_each_retry_but_never_the_key
      lines = []
      logger = Logger.new(StringIO.new)
      logger.formatter = ->(severity, _, _, message) { lines << "#{severity} #{message}" }
      stub_request(:get, "#{BASE}/v1/funds").with(query: { "page" => "2" })
                                            .to_return({ status: 429, headers: { "Retry-After" => "3" } },
                                                       json_response(envelope([])))

      Client.new(api_key: "s3cret", logger: logger, sleeper: ->(_) {}).funds.list(page: 2)

      assert_equal 2, lines.size
      assert_match(/\AWARN Givebutter answered 429; waiting 3s before retry 1 of 4\z/, lines.first)
      assert_match(%r{\ADEBUG GET /v1/funds\?page=2 200 \(\d+\.\d+s\)\z}, lines.last)
      refute_match(/s3cret/, lines.join)
    end
  end
end
