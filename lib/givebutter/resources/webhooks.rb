# frozen_string_literal: true

module Givebutter
  module Resources
    # Webhooks, and the log of each one's deliveries.
    class Webhooks < Base
      PATH = "v1/webhooks"

      # The events a webhook can subscribe to.
      EVENTS = %w[campaign.created campaign.updated ticket.created transaction.succeeded contact.created
                  plan.canceled plan.created plan.failed plan.paused plan.resumed plan.updated refund.created].freeze

      def list(**params) = page_of(PATH, params, record: Webhook)
      def each(**params, &) = each_of(PATH, params, record: Webhook, &)
      def find(id) = one(path(PATH, id), record: Webhook)

      # `url` is required, with `events` (a list from EVENTS) or a single
      # `event`; `name` and `enabled` are optional.
      def create(**attributes) = super(PATH, attributes, record: Webhook)

      # `url` and `events` are both required on an update.
      def update(id, **attributes) = super(path(PATH, id), attributes, record: Webhook)
      def delete(id) = destroy(path(PATH, id))

      def activities(webhook_id) = WebhookActivities.new(client, webhook_id)
    end

    # The deliveries one webhook has made. Read-only.
    class WebhookActivities < Base
      def initialize(client, webhook_id)
        super(client)
        @webhook_id = webhook_id
      end

      def list(**params) = page_of(scoped, params, record: WebhookActivity)
      def each(**params, &) = each_of(scoped, params, record: WebhookActivity, &)
      def find(id) = one(scoped(id), record: WebhookActivity)

      private

      def scoped(*parts) = path(Webhooks::PATH, @webhook_id, "activities", *parts)
    end
  end
end
