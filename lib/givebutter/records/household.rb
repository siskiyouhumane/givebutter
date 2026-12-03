# frozen_string_literal: true

module Givebutter
  # Contacts who live at one address. The `contacts` on a household from
  # the list endpoint are abbreviated; those on one fetched by id are full.
  class Household < Record
    attribute :id, :name, :head_contact_id, :account_id, :envelope_name, :note
    attribute :created_at, :updated_at, as: :time
    attribute :contacts, as: [Contact]
  end
end
