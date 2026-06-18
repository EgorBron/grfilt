// WARNING: This is the one file that is AI-generated. Honestly I need to maintain a such test suite by myself but I will do that later.
package grfilt_test

import (
	"testing"

	"txts.su/grfilt"
)

// TestFilterItemBasicEval tests basic grfilt.FilterItem evaluation
func TestFilterItemBasicEval(t *testing.T) {
	tests := []struct {
		name     string
		filter   *grfilt.FilterItem[int]
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:     "filter passes when predicate is true",
			filter:   grfilt.NewFilter("age", func(v int) bool { return v > 18 }),
			input:    map[grfilt.FieldDescriptor]any{"age": 25},
			expected: true,
		},
		{
			name:     "filter fails when predicate is false",
			filter:   grfilt.NewFilter("age", func(v int) bool { return v > 18 }),
			input:    map[grfilt.FieldDescriptor]any{"age": 15},
			expected: false,
		},
		{
			name:     "filter fails when field is missing and default is false",
			filter:   grfilt.NewFilter("age", func(v int) bool { return v > 18 }),
			input:    map[grfilt.FieldDescriptor]any{},
			expected: false,
		},
		{
			name:     "filter passes when field is missing and default is true",
			filter:   grfilt.NewFilter("age", func(v int) bool { return v > 18 }).WithMissingFieldBehavior(true),
			input:    map[grfilt.FieldDescriptor]any{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.filter.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestFilterItemNot tests grfilt.FilterItem negation
func TestFilterItemNot(t *testing.T) {
	filter := grfilt.NewFilter("age", func(v int) bool { return v > 18 })

	input := map[grfilt.FieldDescriptor]any{"age": 25}
	if filter.Eval(input) != true {
		t.Fatal("filter should pass without negation")
	}

	negatedFilter := filter.Not()
	if negatedFilter.Eval(input) != false {
		t.Error("negated filter should fail")
	}

	// Test double negation
	doubleNegated := negatedFilter.Not()
	if doubleNegated.Eval(input) != true {
		t.Error("double negated filter should pass")
	}
}

// TestFilterItemWithDifferentTypes tests grfilt.FilterItem with various types
func TestFilterItemWithDifferentTypes(t *testing.T) {
	tests := []struct {
		name     string
		filter   grfilt.Filter
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:     "string filter",
			filter:   grfilt.NewFilter("name", func(v string) bool { return v == "Alice" }),
			input:    map[grfilt.FieldDescriptor]any{"name": "Alice"},
			expected: true,
		},
		{
			name:     "bool filter",
			filter:   grfilt.NewFilter("active", func(v bool) bool { return v }),
			input:    map[grfilt.FieldDescriptor]any{"active": true},
			expected: true,
		},
		{
			name:     "float filter",
			filter:   grfilt.NewFilter("score", func(v float64) bool { return v >= 9.5 }),
			input:    map[grfilt.FieldDescriptor]any{"score": 9.7},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.filter.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestCompositeFilterAND tests CompositeFilter (AND operation)
func TestCompositeFilterAND(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	filter2 := grfilt.NewFilter("status", func(v string) bool { return v == "active" })

	tests := []struct {
		name     string
		filters  []grfilt.Filter
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:    "all filters pass",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":    25,
				"status": "active",
			},
			expected: true,
		},
		{
			name:    "first filter fails",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "active",
			},
			expected: false,
		},
		{
			name:    "second filter fails",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":    25,
				"status": "inactive",
			},
			expected: false,
		},
		{
			name:    "both filters fail",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "inactive",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composite := grfilt.NewComposite(tt.filters...)
			result := composite.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestCompositeFilterNot tests CompositeFilter negation
func TestCompositeFilterNot(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	filter2 := grfilt.NewFilter("status", func(v string) bool { return v == "active" })

	input := map[grfilt.FieldDescriptor]any{
		"age":    25,
		"status": "active",
	}

	composite := grfilt.NewComposite(filter1, filter2)
	if !composite.Eval(input) {
		t.Fatal("composite filter should pass")
	}

	negated := composite.Not()
	if negated.Eval(input) != false {
		t.Error("negated composite should fail when all filters pass")
	}

	negated.Not() // double negate
	if negated.Eval(input) != true {
		t.Error("double negated composite should pass")
	}
}

// TestEitherFilterOR tests EitherFilter (OR operation)
func TestEitherFilterOR(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 65 })
	filter2 := grfilt.NewFilter("disabled", func(v bool) bool { return v })

	tests := []struct {
		name     string
		filters  []grfilt.Filter
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:    "first filter passes",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":      70,
				"disabled": false,
			},
			expected: true,
		},
		{
			name:    "second filter passes",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":      30,
				"disabled": true,
			},
			expected: true,
		},
		{
			name:    "both filters pass",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":      70,
				"disabled": true,
			},
			expected: true,
		},
		{
			name:    "no filters pass",
			filters: []grfilt.Filter{filter1, filter2},
			input: map[grfilt.FieldDescriptor]any{
				"age":      30,
				"disabled": false,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			either := grfilt.NewEither(tt.filters...)
			result := either.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestEitherFilterNot tests EitherFilter negation
func TestEitherFilterNot(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 65 })
	filter2 := grfilt.NewFilter("disabled", func(v bool) bool { return v })

	input := map[grfilt.FieldDescriptor]any{
		"age":      30,
		"disabled": false,
	}

	either := grfilt.NewEither(filter1, filter2)
	if either.Eval(input) != false {
		t.Fatal("either filter should fail when no filters pass")
	}

	negated := either.Not()
	if negated.Eval(input) != true {
		t.Error("negated either should pass when all filters fail")
	}
}

// TestChainedFiltersAnd tests chaining with And()
func TestChainedFiltersAnd(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	filter2 := grfilt.NewFilter("status", func(v string) bool { return v == "active" })
	filter3 := grfilt.NewFilter("role", func(v string) bool { return v == "admin" })

	// Chain: filter1 AND filter2 AND filter3
	chained := filter1.And(filter2, filter3)

	input := map[grfilt.FieldDescriptor]any{
		"age":    25,
		"status": "active",
		"role":   "admin",
	}

	if !chained.Eval(input) {
		t.Error("chained AND filter should pass when all conditions are met")
	}

	inputFail := map[grfilt.FieldDescriptor]any{
		"age":    25,
		"status": "inactive",
		"role":   "admin",
	}

	if chained.Eval(inputFail) {
		t.Error("chained AND filter should fail when one condition is not met")
	}
}

// TestChainedFiltersOr tests chaining with Or()
func TestChainedFiltersOr(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 65 })
	filter2 := grfilt.NewFilter("vip", func(v bool) bool { return v })
	filter3 := grfilt.NewFilter("tier", func(v string) bool { return v == "platinum" })

	// Chain: filter1 OR filter2 OR filter3
	chained := filter1.Or(filter2, filter3)

	testCases := []struct {
		name     string
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name: "first condition passes",
			input: map[grfilt.FieldDescriptor]any{
				"age":  70,
				"vip":  false,
				"tier": "gold",
			},
			expected: true,
		},
		{
			name: "second condition passes",
			input: map[grfilt.FieldDescriptor]any{
				"age":  30,
				"vip":  true,
				"tier": "gold",
			},
			expected: true,
		},
		{
			name: "third condition passes",
			input: map[grfilt.FieldDescriptor]any{
				"age":  30,
				"vip":  false,
				"tier": "platinum",
			},
			expected: true,
		},
		{
			name: "no conditions pass",
			input: map[grfilt.FieldDescriptor]any{
				"age":  30,
				"vip":  false,
				"tier": "bronze",
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := chained.Eval(tc.input)
			if result != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, result)
			}
		})
	}
}

// TestComplexFilterComposition tests complex combinations of AND/OR
func TestComplexFilterComposition(t *testing.T) {
	// Scenario: (age >= 18 AND status == "active") OR (vip == true)
	ageFilter := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	statusFilter := grfilt.NewFilter("status", func(v string) bool { return v == "active" })
	vipFilter := grfilt.NewFilter("vip", func(v bool) bool { return v })

	composite := ageFilter.And(statusFilter)
	complex := composite.Or(vipFilter)

	tests := []struct {
		name     string
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name: "age and status match",
			input: map[grfilt.FieldDescriptor]any{
				"age":    25,
				"status": "active",
				"vip":    false,
			},
			expected: true,
		},
		{
			name: "vip is true",
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "inactive",
				"vip":    true,
			},
			expected: true,
		},
		{
			name: "neither condition passes",
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "inactive",
				"vip":    false,
			},
			expected: false,
		},
		{
			name: "only age matches but not status",
			input: map[grfilt.FieldDescriptor]any{
				"age":    25,
				"status": "inactive",
				"vip":    false,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := complex.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestCompositeAndEitherChaining tests mixing CompositeFilter and EitherFilter
func TestCompositeAndEitherChaining(t *testing.T) {
	filter1 := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	filter2 := grfilt.NewFilter("status", func(v string) bool { return v == "active" })

	composite := grfilt.NewComposite(filter1, filter2)
	filter3 := grfilt.NewFilter("premium", func(v bool) bool { return v })

	// composite AND filter3 should create a new CompositeFilter
	chained := composite.And(filter3)

	input := map[grfilt.FieldDescriptor]any{
		"age":     25,
		"status":  "active",
		"premium": true,
	}

	if !chained.Eval(input) {
		t.Error("chained composite.And() should pass when all filters pass")
	}
}

// TestCombineFilterArrays tests the utility function
func TestCombineFilterArrays(t *testing.T) {
	filter1 := grfilt.NewFilter("a", func(v int) bool { return v > 0 })
	filter2 := grfilt.NewFilter("b", func(v int) bool { return v > 0 })
	filter3 := grfilt.NewFilter("c", func(v int) bool { return v > 0 })

	existing := []grfilt.Filter{filter1, filter2}
	additional := []grfilt.Filter{filter3}

	combined := grfilt.CombineFilterArrays(grfilt.NewComposite, existing, additional)

	input := map[grfilt.FieldDescriptor]any{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	if !combined.Eval(input) {
		t.Error("combined filters should pass when all filters pass")
	}
}

// TestCombineFilters tests the utility function with a single filter
func TestCombineFilters(t *testing.T) {
	filter1 := grfilt.NewFilter("a", func(v int) bool { return v > 0 })
	filter2 := grfilt.NewFilter("b", func(v int) bool { return v > 0 })
	filter3 := grfilt.NewFilter("c", func(v int) bool { return v > 0 })

	additional := []grfilt.Filter{filter2, filter3}

	combined := grfilt.CombineFilters(grfilt.NewComposite, filter1, additional)

	input := map[grfilt.FieldDescriptor]any{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	if !combined.Eval(input) {
		t.Error("combined filters should pass when all filters pass")
	}
}

// TestTypeCoercionFailure tests when a field has wrong type
func TestTypeCoercionFailure(t *testing.T) {
	filter := grfilt.NewFilter("age", func(v int) bool { return v > 18 })

	// Pass a string instead of int
	input := map[grfilt.FieldDescriptor]any{"age": "not a number"}

	result := filter.Eval(input)
	if result != false {
		t.Error("filter should return false when type coercion fails and returnTrueIfFieldNotFound is false")
	}

	// With optional behavior
	optionalFilter := grfilt.NewFilter("age", func(v int) bool { return v > 18 }).WithMissingFieldBehavior(true)
	if optionalFilter.Eval(input) != true {
		t.Error("optional filter should return true when type coercion fails")
	}
}

// TestEmptyFilters tests behavior with empty filter arrays
func TestEmptyFilters(t *testing.T) {
	// Empty composite should pass (AND identity)
	emptyComposite := grfilt.NewComposite()
	if !emptyComposite.Eval(map[grfilt.FieldDescriptor]any{}) {
		t.Error("empty composite filter should return true (AND identity)")
	}

	// Empty either should fail (OR identity)
	emptyEither := grfilt.NewEither()
	if emptyEither.Eval(map[grfilt.FieldDescriptor]any{}) {
		t.Error("empty either filter should return false (OR identity)")
	}
}

// TestEmptyInput tests behavior with empty input map
func TestEmptyInput(t *testing.T) {
	filter := grfilt.NewFilter("age", func(v int) bool { return v > 18 })

	// Should return false by default
	if filter.Eval(map[grfilt.FieldDescriptor]any{}) {
		t.Error("filter should return false for missing field by default")
	}

	// Should return true when optional
	optionalFilter := filter.WithMissingFieldBehavior(true)
	if !optionalFilter.Eval(map[grfilt.FieldDescriptor]any{}) {
		t.Error("optional filter should return true for missing field")
	}
}

// TestMultipleNegations tests toggling negation multiple times
func TestMultipleNegations(t *testing.T) {
	// this mess is required to test negates separately
	filter := grfilt.NewFilter("age", func(v int) bool { return v > 18 })
	filterOneNeg := grfilt.NewFilter("age", func(v int) bool { return v > 18 })
	filterTwoNeg := grfilt.NewFilter("age", func(v int) bool { return v > 18 })
	filterTriNeg := grfilt.NewFilter("age", func(v int) bool { return v > 18 })
	input := map[grfilt.FieldDescriptor]any{"age": 25}

	original := filter.Eval(input) // true

	once := filterOneNeg.Not().Eval(input)               // false
	twice := filterTwoNeg.Not().Not().Eval(input)        // true
	thrice := filterTriNeg.Not().Not().Not().Eval(input) // false

	if !original {
		t.Error("original filter should return true")
	}
	if once {
		t.Error("single negation should return false")
	}
	if !twice {
		t.Error("double negation should return true")
	}
	if thrice {
		t.Error("triple negation should return false")
	}
}

// TestFilterInterfaceImplementation verifies all types implement grfilt.Filter interface
func TestFilterInterfaceImplementation(t *testing.T) {
	var _ grfilt.Filter = grfilt.NewFilter("test", func(v int) bool { return true })
	var _ grfilt.Filter = grfilt.NewComposite()
	var _ grfilt.Filter = grfilt.NewEither()
}

// TestComplexChainWithNegation tests complex chains with negation
func TestComplexChainWithNegation(t *testing.T) {
	// Scenario: NOT ((age >= 18 AND status == "active") OR vip == true)
	ageFilter := grfilt.NewFilter("age", func(v int) bool { return v >= 18 })
	statusFilter := grfilt.NewFilter("status", func(v string) bool { return v == "active" })
	vipFilter := grfilt.NewFilter("vip", func(v bool) bool { return v })

	composite := ageFilter.And(statusFilter)
	complex := composite.Or(vipFilter)
	negated := complex.Not()

	tests := []struct {
		name     string
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name: "not (age and status)",
			input: map[grfilt.FieldDescriptor]any{
				"age":    25,
				"status": "active",
				"vip":    false,
			},
			expected: false,
		},
		{
			name: "not vip",
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "inactive",
				"vip":    true,
			},
			expected: false,
		},
		{
			name: "not any condition",
			input: map[grfilt.FieldDescriptor]any{
				"age":    15,
				"status": "inactive",
				"vip":    false,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := negated.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestLargeFilterChain tests chaining many filters together
func TestLargeFilterChain(t *testing.T) {
	filter1 := grfilt.NewFilter("a", func(v int) bool { return v > 0 })
	filter2 := grfilt.NewFilter("b", func(v int) bool { return v > 0 })
	filter3 := grfilt.NewFilter("c", func(v int) bool { return v > 0 })
	filter4 := grfilt.NewFilter("d", func(v int) bool { return v > 0 })
	filter5 := grfilt.NewFilter("e", func(v int) bool { return v > 0 })

	// Chain multiple filters
	chained := filter1.And(filter2, filter3, filter4, filter5)

	allPass := map[grfilt.FieldDescriptor]any{
		"a": 1, "b": 2, "c": 3, "d": 4, "e": 5,
	}

	if !chained.Eval(allPass) {
		t.Error("all filters should pass")
	}

	oneFails := map[grfilt.FieldDescriptor]any{
		"a": 1, "b": 2, "c": 3, "d": 0, "e": 5,
	}

	if chained.Eval(oneFails) {
		t.Error("at least one filter should fail")
	}
}

// TestOrAfterAnd tests Or operation after And operation
func TestOrAfterAnd(t *testing.T) {
	// (filter1 AND filter2) OR filter3
	filter1 := grfilt.NewFilter("x", func(v int) bool { return v > 10 })
	filter2 := grfilt.NewFilter("y", func(v int) bool { return v > 20 })
	filter3 := grfilt.NewFilter("z", func(v bool) bool { return v })

	andChain := filter1.And(filter2)
	orChain := andChain.Or(filter3)

	tests := []struct {
		name     string
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:     "and succeeds",
			input:    map[grfilt.FieldDescriptor]any{"x": 15, "y": 25, "z": false},
			expected: true,
		},
		{
			name:     "or saves it",
			input:    map[grfilt.FieldDescriptor]any{"x": 5, "y": 5, "z": true},
			expected: true,
		},
		{
			name:     "both fail",
			input:    map[grfilt.FieldDescriptor]any{"x": 5, "y": 5, "z": false},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := orChain.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestAndAfterOr tests And operation after Or operation
func TestAndAfterOr(t *testing.T) {
	// (filter1 OR filter2) AND filter3
	filter1 := grfilt.NewFilter("x", func(v int) bool { return v > 10 })
	filter2 := grfilt.NewFilter("y", func(v int) bool { return v > 20 })
	filter3 := grfilt.NewFilter("z", func(v bool) bool { return v })

	orChain := filter1.Or(filter2)
	andChain := orChain.And(filter3)

	tests := []struct {
		name     string
		input    map[grfilt.FieldDescriptor]any
		expected bool
	}{
		{
			name:     "or and and both succeed",
			input:    map[grfilt.FieldDescriptor]any{"x": 15, "y": 5, "z": true},
			expected: true,
		},
		{
			name:     "or succeeds but and fails",
			input:    map[grfilt.FieldDescriptor]any{"x": 15, "y": 5, "z": false},
			expected: false,
		},
		{
			name:     "or fails",
			input:    map[grfilt.FieldDescriptor]any{"x": 5, "y": 5, "z": true},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := andChain.Eval(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestWithMissingFieldBehaviorChaining tests that WithMissingFieldBehavior returns the same filter
func TestWithMissingFieldBehaviorChaining(t *testing.T) {
	filter := grfilt.NewFilter("age", func(v int) bool { return v > 18 })

	// Should be chainable
	result := filter.WithMissingFieldBehavior(true).Eval(map[grfilt.FieldDescriptor]any{})

	if !result {
		t.Error("should return true when field is missing and behavior is set to true")
	}
}

// BenchmarkFilterEval benchmarks basic filter evaluation
func BenchmarkFilterEval(b *testing.B) {
	filter := grfilt.NewFilter("value", func(v int) bool { return v > 100 })
	input := map[grfilt.FieldDescriptor]any{"value": 150}

	for b.Loop() {
		filter.Eval(input)
	}
}

// BenchmarkCompositeFilterEval benchmarks composite filter evaluation
func BenchmarkCompositeFilterEval(b *testing.B) {
	filter1 := grfilt.NewFilter("a", func(v int) bool { return v > 0 })
	filter2 := grfilt.NewFilter("b", func(v int) bool { return v > 0 })
	filter3 := grfilt.NewFilter("c", func(v int) bool { return v > 0 })

	composite := grfilt.NewComposite(filter1, filter2, filter3)
	input := map[grfilt.FieldDescriptor]any{"a": 1, "b": 2, "c": 3}

	for b.Loop() {
		composite.Eval(input)
	}
}

// BenchmarkComplexChain benchmarks complex filter chains
func BenchmarkComplexChain(b *testing.B) {
	f1 := grfilt.NewFilter("a", func(v int) bool { return v > 0 })
	f2 := grfilt.NewFilter("b", func(v int) bool { return v > 0 })
	f3 := grfilt.NewFilter("c", func(v int) bool { return v > 0 })
	f4 := grfilt.NewFilter("d", func(v int) bool { return v > 0 })

	chain := f1.And(f2).Or(f3.And(f4))
	input := map[grfilt.FieldDescriptor]any{"a": 1, "b": 2, "c": 3, "d": 4}

	for b.Loop() {
		chain.Eval(input)
	}
}

// BenchmarkCompositeEitherFilterMassiveEval benchmarks the whole library capabilities
// with dozens of filters and complex nested compositions
func BenchmarkCompositeEitherFilterMassiveEval(b *testing.B) {
	// Create many individual filters covering various scenarios
	ageFilter := grfilt.NewFilter("age", func(v int) bool { return v >= 18 && v <= 120 })
	scoreFilter := grfilt.NewFilter("score", func(v float64) bool { return v >= 70.0 })
	activeFilter := grfilt.NewFilter("active", func(v bool) bool { return v })
	premiumFilter := grfilt.NewFilter("premium", func(v bool) bool { return v })
	verifiedFilter := grfilt.NewFilter("verified", func(v bool) bool { return v })

	statusFilter := grfilt.NewFilter("status", func(v string) bool { return v == "active" || v == "pending" })
	// tierFilter := grfilt.NewFilter("tier", func(v string) bool { return v == "gold" || v == "platinum" })
	countryFilter := grfilt.NewFilter("country", func(v string) bool { return v == "US" || v == "CA" || v == "GB" })
	roleFilter := grfilt.NewFilter("role", func(v string) bool { return v == "admin" || v == "moderator" })

	logins := grfilt.NewFilter("logins", func(v int) bool { return v >= 5 })
	posts := grfilt.NewFilter("posts", func(v int) bool { return v >= 10 })
	followers := grfilt.NewFilter("followers", func(v int) bool { return v >= 100 })
	friends := grfilt.NewFilter("friends", func(v int) bool { return v >= 20 })

	reputation := grfilt.NewFilter("reputation", func(v float64) bool { return v >= 4.5 })
	joinedDays := grfilt.NewFilter("joined_days", func(v int) bool { return v >= 30 })
	lastActive := grfilt.NewFilter("last_active_hours", func(v int) bool { return v <= 48 })
	badges := grfilt.NewFilter("badges", func(v int) bool { return v >= 3 })

	verified2fa := grfilt.NewFilter("verified_2fa", func(v bool) bool { return v })
	emailConfirmed := grfilt.NewFilter("email_confirmed", func(v bool) bool { return v })
	privacyAccepted := grfilt.NewFilter("privacy_accepted", func(v bool) bool { return v })
	termsAccepted := grfilt.NewFilter("terms_accepted", func(v bool) bool { return v })

	paymentVerified := grfilt.NewFilter("payment_verified", func(v bool) bool { return v })
	noSuspension := grfilt.NewFilter("suspended", func(v bool) bool { return !v })
	noViolations := grfilt.NewFilter("violations", func(v int) bool { return v == 0 })
	accountAgeMonths := grfilt.NewFilter("account_age_months", func(v int) bool { return v >= 6 })

	communityRating := grfilt.NewFilter("community_rating", func(v float64) bool { return v >= 3.0 })
	supportScore := grfilt.NewFilter("support_score", func(v float64) bool { return v >= 80.0 })
	engagementScore := grfilt.NewFilter("engagement_score", func(v float64) bool { return v >= 60.0 })
	qualityScore := grfilt.NewFilter("quality_score", func(v float64) bool { return v >= 75.0 })

	// Build complex nested filter composition
	// Tier 1: Basic user requirements (age, active, basic verification)
	basicRequirements := ageFilter.And(activeFilter, emailConfirmed)

	// Tier 2: Status and location checks
	statusAndLocation := statusFilter.And(countryFilter)

	// Tier 3: Security checks
	securityChecks := verified2fa.And(privacyAccepted, termsAccepted, noSuspension)

	// Tier 4: Account maturity
	accountMaturity := accountAgeMonths.And(joinedDays, lastActive.Not())

	// Tier 5: Engagement metrics
	engagement := logins.And(posts, followers, friends)

	// Tier 6: Quality and reputation
	quality := scoreFilter.And(reputation, communityRating, qualityScore)

	// Tier 7: Special statuses (premium or verified)
	specialStatus := premiumFilter.Or(verifiedFilter, roleFilter)

	// Tier 8: Advanced metrics
	advancedMetrics := badges.And(supportScore, engagementScore)

	// Combine all tiers with different logic:
	// (basicRequirements AND statusAndLocation AND securityChecks)
	part1 := basicRequirements.And(statusAndLocation, securityChecks)

	// (accountMaturity AND engagement AND quality)
	part2 := accountMaturity.And(engagement, quality)

	// (specialStatus AND advancedMetrics)
	part3 := specialStatus.And(advancedMetrics)

	// Final: (part1 AND part2) OR (part3 AND paymentVerified AND noViolations)
	finalFilter := part1.And(part2).Or(part3.And(paymentVerified, noViolations))

	// Create comprehensive input data
	input := map[grfilt.FieldDescriptor]any{
		"age":                32,
		"score":              85.5,
		"active":             true,
		"premium":            true,
		"verified":           true,
		"status":             "active",
		"tier":               "platinum",
		"country":            "US",
		"role":               "moderator",
		"logins":             45,
		"posts":              234,
		"followers":          5000,
		"friends":            150,
		"reputation":         4.8,
		"joined_days":        720,
		"last_active_hours":  2,
		"badges":             12,
		"verified_2fa":       true,
		"email_confirmed":    true,
		"privacy_accepted":   true,
		"terms_accepted":     true,
		"payment_verified":   true,
		"suspended":          false,
		"violations":         0,
		"account_age_months": 24,
		"community_rating":   4.6,
		"support_score":      92.0,
		"engagement_score":   87.5,
		"quality_score":      89.0,
	}

	for b.Loop() {
		finalFilter.Eval(input)
	}
}
