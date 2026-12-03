# frozen_string_literal: true

require_relative "lib/givebutter/version"

Gem::Specification.new do |spec|
  spec.name = "givebutter"
  spec.version = Givebutter::VERSION
  spec.authors = ["Siskiyou Humane Society"]

  spec.summary = "Ruby client for the Givebutter API."
  spec.description = <<~DESCRIPTION
    A complete, dependency-free Ruby client for the Givebutter fundraising
    platform's REST API: campaigns, contacts, transactions, funds,
    households, plans, pledges, tickets, payouts, messages and webhooks,
    with automatic pagination, rate-limit retries and typed records.
  DESCRIPTION
  spec.homepage = "https://github.com/siskiyouhumane/givebutter"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 3.2"

  spec.metadata["source_code_uri"] = spec.homepage
  spec.metadata["changelog_uri"] = "#{spec.homepage}/blob/main/CHANGELOG.md"
  spec.metadata["rubygems_mfa_required"] = "true"

  spec.files = Dir["lib/**/*.rb", "LICENSE", "README.md", "CHANGELOG.md"]
  spec.require_paths = ["lib"]
end
