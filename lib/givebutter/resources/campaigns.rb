# frozen_string_literal: true

module Givebutter
  module Resources
    # Campaigns, and through them their members, teams, tickets and discount codes.
    class Campaigns < Base
      PATH = "v1/campaigns"

      # One page. `public: true` lists only listed campaigns, `false` only
      # unlisted ones; `scope` is Givebutter's own filter.
      def list(**params) = page_of(PATH, params, record: Campaign)

      # Every campaign, page after page.
      def each(**params, &) = each_of(PATH, params, record: Campaign, &)

      def find(id) = one(path(PATH, id), record: Campaign)

      # `type` (general, collect, fundraise or event) and `title` are required.
      def create(**attributes) = super(PATH, attributes, record: Campaign)
      def update(id, **attributes) = super(path(PATH, id), attributes, record: Campaign)

      # Raises ConflictError when the campaign has raised money.
      def delete(id) = destroy(path(PATH, id))

      def members(campaign_id) = CampaignMembers.new(client, campaign_id)
      def teams(campaign_id) = CampaignTeams.new(client, campaign_id)
      def tickets(campaign_id) = CampaignTickets.new(client, campaign_id)
      def discount_codes(campaign_id) = DiscountCodes.new(client, campaign_id)
    end

    # The endpoints under one campaign.
    class CampaignScoped < Base
      def initialize(client, campaign_id)
        super(client)
        @campaign_id = campaign_id
      end

      protected

      def scoped(*parts) = path(Campaigns::PATH, @campaign_id, self.class::SEGMENT, *parts)
    end

    # The fundraisers who joined a campaign. Members can be read and removed.
    class CampaignMembers < CampaignScoped
      SEGMENT = "members"

      def list(**params) = page_of(scoped, params, record: CampaignMember)
      def each(**params, &) = each_of(scoped, params, record: CampaignMember, &)
      def find(id) = one(scoped(id), record: CampaignMember)
      def delete(id) = destroy(scoped(id))
    end

    # The teams within a campaign. Teams can be read and removed.
    class CampaignTeams < CampaignScoped
      SEGMENT = "teams"

      def list(**params) = page_of(scoped, params, record: CampaignTeam)
      def each(**params, &) = each_of(scoped, params, record: CampaignTeam, &)
      def find(id) = one(scoped(id), record: CampaignTeam)
      def delete(id) = destroy(scoped(id))
    end

    # The ticket types an event campaign sells. (Tickets sold are Tickets.)
    class CampaignTickets < CampaignScoped
      SEGMENT = "items/tickets"

      def list(**params) = page_of(scoped, params, record: CampaignTicket)
      def each(**params, &) = each_of(scoped, params, record: CampaignTicket, &)
      def find(id) = one(scoped(id), record: CampaignTicket)

      # `name` and `price` are required.
      def create(**attributes) = super(scoped, attributes, record: CampaignTicket)
    end

    # A campaign's discount codes.
    class DiscountCodes < CampaignScoped
      SEGMENT = "discount-codes"

      def list(**params) = page_of(scoped, params, record: DiscountCode)
      def each(**params, &) = each_of(scoped, params, record: DiscountCode, &)
      def find(id) = one(scoped(id), record: DiscountCode)

      # `code`, `type` (percentage or fixed), `amount` and `active` are required.
      def create(**attributes) = super(scoped, attributes, record: DiscountCode)

      # `amount` is required on every update.
      def update(id, **attributes) = super(scoped(id), attributes, record: DiscountCode)

      # Raises ValidationError once the code has been used; set it inactive instead.
      def delete(id) = destroy(scoped(id))
    end
  end
end
