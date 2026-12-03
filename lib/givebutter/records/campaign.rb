# frozen_string_literal: true

module Givebutter
  # One of a campaign's settings, by name.
  class CampaignSetting < Record
    attribute :name, :value
  end

  # The event an event campaign is for.
  class Event < Record
    attribute :title, :type, :location_name, :address_formatted, :google_place_id, :timezone, :details
    flag :private, :tickets_required, :livestream
    attribute :start_at, :end_at, :livestream_start_at, :livestream_end_at, :created_at, :updated_at, as: :time
  end

  # A fundraising campaign.
  class Campaign < Record
    TYPES = %w[general collect fundraise event].freeze

    attribute :id, :code, :account_id, :event_id, :type, :title, :subtitle, :description, :slug, :url, :goal, :raised,
              :donors, :currency, :cover, :status, :timezone
    flag :public
    attribute :end_at, :created_at, :updated_at, as: :time
    attribute :event, as: Event
    attribute :settings, as: [CampaignSetting]

    # The value of the setting with this name, or nil.
    def setting(name) = settings.find { |setting| setting.name == name.to_s }&.value
  end

  # A fundraiser who joined a campaign.
  class CampaignMember < Record
    attribute :id, :first_name, :last_name, :display_name, :email, :phone, :picture, :raised, :goal, :donors, :items,
              :url
    attribute :created_at, :updated_at, as: :time
  end

  # A team within a campaign.
  class CampaignTeam < Record
    attribute :id, :name, :logo, :slug, :url, :raised, :goal, :supporters, :members
    attribute :created_at, :updated_at, as: :time
  end

  # A kind of ticket an event campaign sells.
  class CampaignTicket < Record
    attribute :id, :campaign_id, :name, :description, :price, :total_quantity, :subtype, :retail_price, :scope,
              :bundles, :custom_fields, :pictures
    flag :active, :bundle_only, :hide_remaining
  end

  # A discount code on a campaign's items.
  class DiscountCode < Record
    TYPES = %w[percentage fixed].freeze

    attribute :id, :campaign_id, :items, :applies_to, :code, :type, :amount, :used, :uses, :total_discount
    flag :active, :all_items, :include_future
    attribute :starts_at, :expires_at, :created_at, :updated_at, as: :time
  end
end
