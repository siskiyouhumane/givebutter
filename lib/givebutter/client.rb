# frozen_string_literal: true

module Givebutter
  # The entry point: one client per API key.
  #
  #   client = Givebutter::Client.new(api_key: ENV.fetch("GIVEBUTTER_API_KEY"))
  #   client.contacts.each { |contact| puts contact.primary_email }
  #   client.transactions.create(method: "cash", amount: "25.00", transacted_at: Time.now, contact_id: 42)
  #
  # Keys are created in the Givebutter dashboard under Settings, Integrations,
  # API Keys.
  class Client
    DEFAULT_BASE_URL = "https://api.givebutter.com"

    attr_reader :http

    # `base_url` is where the API lives; the versioned path is added per
    # request. The rest tunes retries and timeouts: see HTTP.
    def initialize(api_key:, base_url: DEFAULT_BASE_URL, **http_options)
      @http = HTTP.new(base_url: base_url, token: api_key, **http_options)
    end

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
