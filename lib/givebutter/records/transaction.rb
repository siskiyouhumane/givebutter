# frozen_string_literal: true

module Givebutter
  # One item within a transaction: a donation, a ticket, a fee.
  class LineItem < Record
    attribute :type, :subtype, :description, :quantity, :price, :discount, :total
    attribute :created_at, :updated_at, as: :time
  end

  # The giving space a transaction was made in.
  class GivingSpace < Record
    attribute :id, :name, :amount, :message
    attribute :created_at, :updated_at, as: :time
  end

  # Who a gift was made in honour or memory of.
  class Dedication < Record
    TYPES = %w[in_memory_of in_honor_of].freeze

    attribute :type, :name, :recipient
    attribute :created_at, :updated_at, as: :time

    def recipient_name = recipient&.dig("name")
    def recipient_email = recipient&.dig("email")
  end

  # A payment: a gift, a ticket sale, an offline payment recorded by hand.
  # Givebutter nests the captured sub-transactions in `transactions`.
  class Transaction < Record
    METHODS = %w[ach card cash check digital_wallet donor_advised_fund paypal venmo cashapp terminal stock in-kind
                 property other none].freeze

    attribute :id, :number, :campaign_id, :campaign_code, :campaign_title, :plan_id, :pledge_id, :team_id,
              :team_name, :member_id, :member_name, :fund_id, :fund_code, :contact_id, :first_name, :last_name,
              :company_name, :company, :email, :phone, :address, :status, :payment_method, :method, :check_number,
              :internal_note, :amount, :fee, :fee_covered, :donated, :payout, :currency, :timezone, :utm_parameters,
              :session_id, :attribution_data, :fair_market_value_amount, :tax_deductible_amount, :payout_id
    flag :is_offline, :is_recurring, :captured, :refunded, :communication_opt_in
    attribute :transacted_at, :created_at, :updated_at, :check_deposited_at, :captured_at, :refunded_at, as: :time
    attribute :giving_space, as: GivingSpace
    attribute :dedication, as: Dedication
    attribute :external_id, as: ExternalId
    attribute :line_items, as: [LineItem]
    attribute :custom_fields, as: [CustomField]
    attribute :transactions, as: [Transaction]
  end
end
