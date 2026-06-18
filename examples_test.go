package grfilt

import (
	"fmt"
)

// Example of a simple filter.
func ExampleNewFilter() {
	ageFilter := NewFilter("age", func(age int) bool {
		return age > 18
	})

	input := map[FieldDescriptor]any{
		"age": 25,
	}

	fmt.Println(ageFilter.Eval(input))
	// Output:
	// true
}

// Example of negation.
func ExampleFilterItem_Not() {
	statusFilter := NewFilter("status", func(status string) bool {
		return status == "active"
	})

	input := map[FieldDescriptor]any{
		"status": "inactive",
	}

	fmt.Println(statusFilter.Eval(input))

	fmt.Println(statusFilter.Not().Eval(input))
	// Output:
	// false
	// true
}

// Example of handling missing fields with WithMissingFieldBehavior.
func ExampleFilterItem_WithMissingFieldBehavior() {
	filter := NewFilter("optional_field", func(val string) bool {
		return val == "expected"
	})

	input := map[FieldDescriptor]any{ /* field is missing */ }

	filterWithMissingTrue := filter.WithMissingFieldBehavior(true)
	fmt.Println(filterWithMissingTrue.Eval(input))

	filterWithMissingFalse := filter.WithMissingFieldBehavior(false)
	fmt.Println(filterWithMissingFalse.Eval(input))
	// Output: true
	// Output: false
}

// Example of combining filters with AND logic using CompositeFilter.
func ExampleCompositeFilter() {
	ageFilter := NewFilter("age", func(age int) bool {
		return age >= 18
	})

	statusFilter := NewFilter("status", func(status string) bool {
		return status == "active"
	})

	// Both conditions must be true
	composite := NewComposite(ageFilter, statusFilter)

	validUser := map[FieldDescriptor]any{
		"age":    25,
		"status": "active",
	}

	invalidUser := map[FieldDescriptor]any{
		"age":    17,
		"status": "active",
	}

	fmt.Println(composite.Eval(validUser))
	fmt.Println(composite.Eval(invalidUser))
	// Output:
	// true
	// false
}

// Example of combining filters with OR logic using EitherFilter
func ExampleEitherFilter() {
	premiumFilter := NewFilter("is_premium", func(isPremium bool) bool {
		return isPremium
	})

	adminFilter := NewFilter("is_admin", func(isAdmin bool) bool {
		return isAdmin
	})

	// At least one condition must be true
	either := NewEither(premiumFilter, adminFilter)

	user1 := map[FieldDescriptor]any{
		"is_premium": true,
		"is_admin":   false,
	}

	user2 := map[FieldDescriptor]any{
		"is_premium": false,
		"is_admin":   false,
	}

	fmt.Println(either.Eval(user1))
	fmt.Println(either.Eval(user2))
	// Output:
	// true
	// false
}

// Example of chaining filters with And() method
func ExampleFilter_And() {
	ageFilter := NewFilter("age", func(age int) bool {
		return age >= 18
	})

	emailFilter := NewFilter("email", func(email string) bool {
		return len(email) > 0
	})

	countryFilter := NewFilter("country", func(country string) bool {
		return country == "AQ"
	})

	// Chain multiple filters with AND
	chained := ageFilter.And(emailFilter, countryFilter)

	validData := map[FieldDescriptor]any{
		"age":     25,
		"email":   "user@example.aq",
		"country": "AQ",
	}

	fmt.Println(chained.Eval(validData))
	// Output: true
}

// Example of chaining filters with Or() method
func ExampleFilter_Or() {
	goldMemberFilter := NewFilter("is_gold_member", func(isGold bool) bool {
		return isGold
	})

	silverMemberFilter := NewFilter("is_silver_member", func(isSilver bool) bool {
		return isSilver
	})

	// User qualifies if they are either gold or silver member
	qualifies := goldMemberFilter.Or(silverMemberFilter)

	user1 := map[FieldDescriptor]any{
		"is_gold_member":   false,
		"is_silver_member": true,
	}

	fmt.Println(qualifies.Eval(user1))
	// Output: true
}

// Example of complex filter composition with And and Or
func ExampleFilter() {
	// User must be (age >= 18 AND active) OR (is_moderator)
	ageFilter := NewFilter("age", func(age int) bool {
		return age >= 18
	})

	statusFilter := NewFilter("status", func(status string) bool {
		return status == "active"
	})

	modFilter := NewFilter("is_moderator", func(isMod bool) bool {
		return isMod
	})

	// (age AND status) OR moderator
	filter := ageFilter.And(statusFilter).Or(modFilter)

	userA := map[FieldDescriptor]any{
		"age":          25,
		"status":       "active",
		"is_moderator": false,
	}

	userB := map[FieldDescriptor]any{
		"age":          16,
		"status":       "banned",
		"is_moderator": true,
	}

	fmt.Println(filter.Eval(userA))
	fmt.Println(filter.Eval(userB))
	// Output:
	// true
	// true
}
