package grfilt

// Represents a set of filters by a logical OR operation.
type EitherFilter struct {
	filters []Filter
	negated bool
}

// Creates a new [EitherFilter] with filters need to be OR'ed.
func NewEither(filters ...Filter) *EitherFilter {
	return &EitherFilter{filters: filters}
}

// Creates a new [EitherFilter] with filters need to be OR'ed.
//
// An alternate name to the [NewEither].
func Or(filters ...Filter) *EitherFilter {
	return &EitherFilter{filters: filters}
}

// Negates the result of OR.
func (f *EitherFilter) Not() Filter {
	f.negated = !f.negated
	return f
}

// Chains the current filter with a new [CompositeFilter] (by currentFilter AND otherFilters mapped with AND).
func (f *EitherFilter) And(otherFilters ...Filter) Filter {
	return CombineFilters(NewComposite, f, otherFilters)
}

// Chains the current filter with a new [EitherFilter] (by currentFilter OR otherFilters mapped with OR).
func (f *EitherFilter) Or(otherFilters ...Filter) Filter {
	return CombineFilters(NewEither, f, otherFilters)
}

// Evaluates the filter by sequentially evaluating all child filters, chaining everything via logical OR.
//
// If at least one child filter succeeds, the result of the function is true.
func (f *EitherFilter) Eval(input map[FieldDescriptor]any) bool {
	result := false
	for _, filter := range f.filters {
		if filter.Eval(input) {
			result = true
			break
		}
	}
	if f.negated {
		result = !result
	}
	return result
}
