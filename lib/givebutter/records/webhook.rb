# frozen_string_literal: true

module Givebutter
  # A webhook subscription.
  class Webhook < Record
    attribute :id, :name, :signature, :events, :url, :last_status, :last_status_description
    flag :enabled
    attribute :last_used_at, :created_at, :updated_at, as: :time
  end

  # One delivery a webhook made.
  class WebhookActivity < Record
    attribute :id, :webhook_id, :status, :status_description, :event, :url, :payload, :response
    attribute :created_at, :updated_at, as: :time
  end
end
