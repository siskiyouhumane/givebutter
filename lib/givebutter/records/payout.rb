# frozen_string_literal: true

module Givebutter
  # Money paid out to the account's bank.
  class Payout < Record
    attribute :id, :campaign_id, :method, :status, :amount, :fee, :tip, :payout, :currency, :address, :memo
    attribute :expected_at, :paid_at, :created_at, :updated_at, as: :time
  end
end
