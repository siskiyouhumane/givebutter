# frozen_string_literal: true

module Givebutter
  # The account an API key belongs to, from the SSO endpoints.
  class Account < Record
    attribute :id, :name, :logo, :cover, :tagline, :description, :slug, :url, :phone, :email, :website, :facebook,
              :linkedin, :twitter, :snapchat, :instagram, :tiktok, :youtube, :last_campaign_id
    attribute :created_at, :updated_at, as: :time
  end
end
