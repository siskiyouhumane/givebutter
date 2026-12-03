# frozen_string_literal: true

require "date"
require "time"

module Givebutter
  # Turns Ruby values into what the API's query string expects: nils are
  # dropped, times are written in ISO 8601, lists are comma-separated, and
  # true and false are spelled out.
  module Params
    module_function

    def query(params)
      params.to_h.filter_map do |key, value|
        value = encode(value)
        [key.to_s, value] unless value.nil?
      end.to_h
    end

    def encode(value)
      case value
      when nil then nil
      when Time, DateTime then value.iso8601
      when Date, true, false then value.to_s
      when Array then value.map { |item| encode(item) }.compact.join(",")
      else value
      end
    end

    # Givebutter's list filters are camelCase ("createdAfter") while Ruby
    # keywords are snake_case; this writes `created_after:` as the API wants
    # it and leaves `page` and `per_page`, the API's own spellings, alone.
    def camelize(params)
      params.to_h.transform_keys do |key|
        name = key.to_s
        %w[page per_page].include?(name) ? name : name.gsub(/_([a-z0-9])/) { Regexp.last_match(1).upcase }
      end
    end
  end
end
