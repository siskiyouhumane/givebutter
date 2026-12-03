# frozen_string_literal: true

module Givebutter
  # One of a contact's email addresses or phone numbers.
  class ContactPoint < Record
    attribute :type, :value
  end

  # A postal address on a contact. Givebutter sends a contact's own
  # addresses without ids; those on an associated company have them.
  class Address < Record
    attribute :id, :account_id, :name, :address_1, :address_2, :city, :state, :zipcode, :country, :type
    flag :is_primary
    attribute :created_at, :updated_at, as: :time
  end

  # An id another system knows the contact by.
  class ExternalId < Record
    attribute :id, :label, :external_id
    attribute :created_at, :updated_at, as: :time
  end

  # A custom field's value on a contact, ticket or transaction.
  class CustomField < Record
    attribute :id, :field_id, :title, :description, :type, :value
    attribute :created_at, :updated_at, as: :time
  end

  # The person who speaks for a company contact.
  class PointOfContact < Record
    attribute :id, :type, :prefix, :first_name, :middle_name, :last_name, :suffix, :gender, :pronouns, :dob,
              :employer, :title, :twitter_url, :linkedin_url, :facebook_url, :tiktok_url, :instagram_url,
              :website_url, :primary_email, :primary_phone
    attribute :emails, :phones, as: [ContactPoint]
    flag :is_email_subscribed, :is_phone_subscribed, :is_address_subscribed
    attribute :address_unsubscribed_at, :archived_at, :created_at, :updated_at, :first_time_supporter_at, as: :time
  end

  # A company a person is associated with.
  class AssociatedCompany < Record
    attribute :id, :type, :company_name, :name_display, :title, :twitter_url, :linkedin_url, :facebook_url,
              :tiktok_url, :instagram_url, :website_url, :image_url, :primary_email, :primary_phone, :note
    attribute :emails, :phones, as: [ContactPoint]
    attribute :addresses, as: [Address]
    attribute :primary_address, as: Address
    flag :is_email_subscribed, :is_phone_subscribed, :is_address_subscribed
    attribute :address_unsubscribed_at, :archived_at, :created_at, :updated_at, :first_time_supporter_at, as: :time
  end

  # A person or company in the account.
  class Contact < Record
    TYPES = %w[individual company].freeze

    attribute :id, :external_id, :type, :prefix, :first_name, :preferred_name, :middle_name, :last_name, :suffix,
              :gender, :pronouns, :dob, :company, :employer, :company_name, :title, :website_url, :twitter_url,
              :linkedin_url, :facebook_url, :tiktok_url, :instagram_url, :primary_email, :primary_phone, :note,
              :last_donation_amount, :stats, :salutation_name
    attribute :emails, :phones, as: [ContactPoint]
    attribute :addresses, as: [Address]
    attribute :primary_address, as: Address
    attribute :point_of_contact, as: PointOfContact
    attribute :associated_companies, as: [AssociatedCompany]
    attribute :external_ids, as: [ExternalId]
    attribute :custom_fields, as: [CustomField]
    flag :is_email_subscribed, :is_phone_subscribed, :is_address_subscribed, :email_opt_in, :sms_opt_in
    attribute :contact_since, :address_unsubscribed_at, :archived_at, :created_at, :updated_at, as: :time

    def company? = type == "company"
    def individual? = !company?
    def archived? = !self["archived_at"].nil?

    # The contact's tags as names. The schema calls the field a string
    # while the API sends a list, so both are read, as is a list of
    # objects with names.
    def tags
      value = self["tags"]
      list = value.is_a?(String) ? value.split(",") : Array(value)
      list.map { |tag| (tag.is_a?(Hash) ? tag["name"] : tag).to_s.strip }.reject(&:empty?)
    end

    def tagged?(tag) = tags.any? { |have| have.casecmp?(tag) }

    def total_contributions = self["stats"]&.dig("total_contributions")
    def recurring_contributions = self["stats"]&.dig("recurring_contributions")
  end

  # A line in a contact's timeline.
  class ContactActivity < Record
    TYPES = %w[email meeting note phone_call sms completed_task volunteer_activity].freeze

    attribute :id, :type, :source, :data, :resource, :resource_type
    attribute :created_by, as: User
    attribute :occurred_at, :created_at, :updated_at, as: :time
  end
end
