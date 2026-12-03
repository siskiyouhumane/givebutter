# frozen_string_literal: true

module Givebutter
  # An email or text sent from Givebutter Engage.
  class Message < Record
    attribute :id, :status, :channel, :internal_name, :subject, :preheader, :body, :recipient_filters,
              :recipient_count
    attribute :sent_at, :sending_at, :created_at, :updated_at, as: :time
  end
end
