# frozen_string_literal: true

module Givebutter
  # A ticket sold to an event.
  class Ticket < Record
    attribute :id, :id_suffix, :transaction_id, :name, :first_name, :last_name, :email, :phone, :title,
              :description, :price, :retail_price, :pdf
    attribute :checked_in_at, :created_at, :updated_at, as: :time
    attribute :custom_fields, as: [CustomField]

    def checked_in? = !self["checked_in_at"].nil?
  end
end
