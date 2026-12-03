# frozen_string_literal: true

module Givebutter
  module Resources
    # The single sign-on endpoints, which answer with the account the key
    # belongs to. They live under /sso/v1 rather than /v1.
    class SSO < Base
      PATH = "sso/v1"

      def account = one(path(PATH, "account"), record: Account)
      def campaign(id) = one(path(PATH, "campaigns", id), record: Campaign)
    end
  end
end
