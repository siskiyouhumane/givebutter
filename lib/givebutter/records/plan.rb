# frozen_string_literal: true

module Givebutter
  # A recurring giving plan.
  class Plan < Record
    attribute :id, :contact_id, :first_name, :last_name, :email, :phone, :frequency, :status, :method, :amount,
              :next_bill_date
    flag :fee_covered
    attribute :start_at, :canceled_at, :created_at, :updated_at, as: :time
  end
end
