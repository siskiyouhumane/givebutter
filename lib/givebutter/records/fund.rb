# frozen_string_literal: true

module Givebutter
  # A fund gifts can be designated to.
  class Fund < Record
    attribute :id, :code, :name, :raised, :supporters
    attribute :created_at, :updated_at, as: :time
  end
end
