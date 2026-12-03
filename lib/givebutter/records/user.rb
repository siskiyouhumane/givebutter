# frozen_string_literal: true

module Givebutter
  # A dashboard user, as named on what they did.
  class User < Record
    attribute :id, :first_name, :last_name, :email
  end
end
