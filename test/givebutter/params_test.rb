# frozen_string_literal: true

require "test_helper"

module Givebutter
  class ParamsTest < Minitest::Test
    def test_camelize_writes_ruby_names_as_the_api_spells_them
      assert_equal({ "createdAfter" => 1, "sortByDesc" => "amount", "page" => 2, "per_page" => 50, "type" => "x",
                     "totalContributionsMin" => 5 },
                   Params.camelize(created_after: 1, sort_by_desc: "amount", page: 2, per_page: 50, type: "x",
                                   totalContributionsMin: 5))
    end

    def test_query_drops_nils_and_encodes_dates_times_lists_and_booleans
      assert_equal({ "a" => "2024-05-06", "b" => "2024-05-06T07:08:09Z", "c" => "1,2", "d" => "false", "e" => 3 },
                   Params.query(a: Date.new(2024, 5, 6), b: Time.utc(2024, 5, 6, 7, 8, 9), c: [1, nil, 2], d: false,
                                e: 3, f: nil))
    end
  end
end
