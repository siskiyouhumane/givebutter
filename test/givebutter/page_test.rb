# frozen_string_literal: true

require "test_helper"

module Givebutter
  class PageTest < Minitest::Test
    def test_a_page_from_an_envelope_knows_its_records_links_and_meta
      page = Page.from(envelope([{ "id" => 1 }, { "id" => 2 }], next_page: true), record: Fund) { :next }

      assert_equal [1, 2], page.map(&:id)
      assert_equal 2, page.size
      assert_equal 2, page.total
      assert_equal 1, page.current_page
      assert_predicate page, :next_page?
      assert_equal :next, page.next_page
    end

    def test_the_last_page_has_no_next
      page = Page.from(envelope([{ "id" => 1 }]), record: Fund) { flunk "fetched past the end" }

      refute_predicate page, :next_page?
      assert_nil page.next_page
    end

    def test_a_bare_list_is_a_page_without_links
      page = Page.from([{ "id" => 1 }, "junk"], record: Household)

      assert_equal [Household.new("id" => 1)], page.to_a
      assert_empty page.links
      refute_predicate page, :next_page?
      assert_nil page.total
    end

    def test_without_links_meta_says_whether_more_follow
      more = Page.new([], meta: { "current_page" => 1, "last_page" => 3 })
      done = Page.new([], meta: { "current_page" => 3, "last_page" => 3 })

      assert_predicate more, :next_page?
      refute_predicate done, :next_page?
      assert_predicate Page.new([]), :empty?
    end
  end
end
