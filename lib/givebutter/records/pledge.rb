# frozen_string_literal: true

module Givebutter
  # A promised gift.
  class Pledge < Record
    attribute :id, :contact_id, :campaign_id, :fund_id, :type, :status, :status_friendly, :amount, :amount_fulfilled,
              :amount_remaining, :installment_frequency, :first_installment_date, :next_installment_date,
              :expected_fulfillment_date, :memo, :fee_coverage_type, :fee_coverage_visibility
    flag :allow_custom_amount, :auto_remind, :include_in_campaign_goal, :tips_enabled
    attribute :last_reminded_at, :canceled_at, :pledged_at, :created_at, :updated_at, as: :time
  end
end
