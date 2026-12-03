# frozen_string_literal: true

module Givebutter
  # The entry point: one client per API key, or `Givebutter.client` once
  # the gem is configured.
  #
  #   client = Givebutter::Client.new(api_key: ENV.fetch("GIVEBUTTER_API_KEY"))
  #   client.contacts.each { |contact| puts contact.primary_email }
  #   client.transactions.create(method: "cash", amount: "25.00", transacted_at: Time.now, contact_id: 42)
  #
  # Keys are created in the Givebutter dashboard under Settings, Integrations,
  # API Keys.
  class Client
    attr_reader :http

    # Every argument defaults to Givebutter.configuration, so `Client.new` alone
    # works once the gem is configured. `base_url` is where the API lives;
    # the versioned path is added per request. The rest tunes retries,
    # timeouts and logging: see HTTP.
    def initialize(**options)
      options = Givebutter.configuration.to_h.merge(options)
      api_key = options.delete(:api_key).to_s
      raise ArgumentError, NO_KEY if api_key.strip.empty?

      @http = HTTP.new(token: api_key, **options)
    end

    NO_KEY = "Givebutter needs an API key: pass api_key: to Client.new, or set it with Givebutter.configure " \
             "(or the GIVEBUTTER_API_KEY environment variable, if your application reads it)."

    def campaigns = @campaigns ||= Resources::Campaigns.new(self)
    def contacts = @contacts ||= Resources::Contacts.new(self)
    def funds = @funds ||= Resources::Funds.new(self)
    def households = @households ||= Resources::Households.new(self)
    def messages = @messages ||= Resources::Messages.new(self)
    def payouts = @payouts ||= Resources::Payouts.new(self)
    def pledges = @pledges ||= Resources::Pledges.new(self)
    def plans = @plans ||= Resources::Plans.new(self)
    def tickets = @tickets ||= Resources::Tickets.new(self)
    def transactions = @transactions ||= Resources::Transactions.new(self)
    def webhooks = @webhooks ||= Resources::Webhooks.new(self)
    def sso = @sso ||= Resources::SSO.new(self)

    # Raw requests, for an endpoint this gem doesn't know yet. Paths are
    # relative to the base URL ("v1/contacts"); bodies and answers are
    # plain hashes.
    def get(path, params = {}) = http.get(path, params)
    def post(path, body = nil) = http.post(path, body)
    def put(path, body = nil) = http.put(path, body)
    def patch(path, body = nil) = http.patch(path, body)
    def delete(path) = http.delete(path)
  end
end
