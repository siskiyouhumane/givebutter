# frozen_string_literal: true

module Givebutter
  # Base class for every error this gem raises on purpose.
  class Error < StandardError; end

  # The request never got an answer: DNS, TLS, a timeout, a dropped socket.
  class ConnectionError < Error; end

  # Givebutter answered with something other than success. `status` is the
  # HTTP status, `body` the parsed JSON (or the raw text when it wasn't
  # JSON), and `headers` the response headers.
  class APIError < Error
    attr_reader :status, :body, :headers

    def initialize(status:, body: nil, headers: {})
      @status = status
      @body = body
      @headers = headers
      super(["Givebutter responded with HTTP #{status}", detail].compact.join(": "))
    end

    private

    # Error bodies are usually { "message" => ... }; a 409 nests it under
    # "error". Anything else is shown as it came, trimmed.
    def detail
      text = body.is_a?(Hash) ? (body["message"] || body.dig("error", "message") || body["error"]) : body
      text = text.to_s.strip
      text.empty? ? nil : text[0, 200]
    end
  end

  # A 4xx: the request was wrong, so sending it again won't help.
  class ClientError < APIError; end

  # 401: the API key is missing, wrong or revoked.
  class AuthenticationError < ClientError; end

  # 403: the key is valid but may not do this.
  class AuthorizationError < ClientError; end

  # 404: no such resource.
  class NotFoundError < ClientError; end

  # 409: the request conflicts with the resource's state, such as deleting a
  # campaign that has raised money.
  class ConflictError < ClientError; end

  # 422: Givebutter rejected a field. `errors` maps each field to its messages.
  class ValidationError < ClientError
    def errors
      body.is_a?(Hash) && body["errors"].is_a?(Hash) ? body["errors"] : {}
    end
  end

  # 429 even after waiting and retrying: Givebutter allows 500 requests a minute.
  class RateLimitError < ClientError; end

  # A 5xx that persisted through every retry.
  class ServerError < APIError; end

  # Which error each status raises.
  module Errors
    BY_STATUS = { 401 => AuthenticationError, 403 => AuthorizationError, 404 => NotFoundError,
                  409 => ConflictError, 422 => ValidationError, 429 => RateLimitError }.freeze

    def self.for(status)
      BY_STATUS.fetch(status) { status >= 500 ? ServerError : ClientError }
    end
  end
end
