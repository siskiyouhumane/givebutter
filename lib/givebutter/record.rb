# frozen_string_literal: true

require "time"

module Givebutter
  # One object as the API sent it. Every field is reachable by name through
  # `[]`, and the documented ones have readers too: `contact.first_name`.
  # Readers for times answer a Time, readers for flags true or false, and
  # readers for nested objects their own records. Nothing is required: a
  # field Givebutter leaves out reads as nil.
  class Record
    TRUE_VALUES = [true, 1, "1", "true"].freeze

    class << self
      def attributes = @attributes ||= []

      def inherited(subclass)
        super
        subclass.instance_variable_set(:@attributes, attributes.dup)
      end

      # Declares readers. `as:` casts the raw value: :time, :boolean, a
      # Record class for a nested object, or [Class] for a list of them.
      def attribute(*names, as: nil)
        names.each do |name|
          attributes << name
          next define_method_reader(as) if name == :method

          define_method(name) { cast(self[name], as) }
        end
      end

      # Readers named after a flag get a `?` form too.
      def flag(*names)
        attribute(*names, as: :boolean)
        names.each { |name| alias_method :"#{name.to_s.delete_prefix('is_')}?", name }
      end

      private

      # Transactions, plans and payouts have a field called `method`. Its
      # reader stands in for Object#method, so given a name it still
      # answers as that does: `transaction.method(:amount)` keeps working.
      def define_method_reader(as)
        define_method(:method) { |*args| args.empty? ? cast(self["method"], as) : super(*args) }
      end
    end

    def initialize(attributes = {})
      @attributes = (attributes || {}).to_h.transform_keys(&:to_s)
    end

    def [](key) = @attributes[key.to_s]
    def key?(key) = @attributes.key?(key.to_s)
    def to_h = @attributes.dup
    def id = self["id"]

    def ==(other) = other.class == self.class && other.to_h == @attributes
    alias eql? ==
    def hash = [self.class, @attributes].hash

    def inspect
      shown = self.class.attributes.first(3).map { |name| "#{name}=#{self[name].inspect}" }
      "#<#{self.class.name} #{shown.join(' ')}>"
    end

    private

    def cast(value, as)
      case as
      when nil then value
      when :time then cast_time(value)
      when :boolean then cast_boolean(value)
      when Array then Array(value).grep(Hash).map { |item| as.first.new(item) }
      else value.is_a?(Hash) ? as.new(value) : nil
      end
    end

    # Givebutter writes times in ISO 8601. One it writes some other way is
    # handed back as it came rather than lost.
    def cast_time(value)
      return value if value.nil? || value.is_a?(Time)

      text = value.to_s.strip
      return nil if text.empty?

      Time.iso8601(text)
    rescue ArgumentError
      value
    end

    # Flags arrive as true, 1 or "1", and the schema calls some of them
    # strings; nil stays nil, since an absent flag isn't a false one.
    def cast_boolean(value)
      return nil if value.nil?

      TRUE_VALUES.include?(value.is_a?(String) ? value.strip.downcase : value)
    end
  end
end
