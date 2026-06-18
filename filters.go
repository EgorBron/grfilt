// grfilt package provides an idiomatic and familiar way to make filtering APIs in your Go modules.
// It takes advantage given by the variadic functions and generic params to make flexible and easy-to-use interface.
//
// The package is relatively small and contains only the base things for your needs.
package grfilt

// The description of the input t
type FieldDescriptor string

// A base interface for all filters
type Filter interface {
	// Negates the result of the current filter's [Filter.Eval]
	Not() Filter

	// Combines the current filter by logical AND operation with the given filters. Each passed filter gets chained by the AND op too.
	//
	// See also: [CompositeFilter]
	And(otherFilters ...Filter) Filter

	// Combines the current filter by logical OR operation with the given filters. Each passed filter gets chained by the OR op too.
	//
	// See also: [EitherFilter]
	Or(otherFilters ...Filter) Filter

	// Evaluates a boolean result of the current filter.
	//
	// Takes a mapping of type descriptors to their values.
	//
	// In general, should return true if the filter applied successfully, and false otherwise.
	Eval(input map[FieldDescriptor]any) (result bool)
}
