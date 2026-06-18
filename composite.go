package grfilt

// Represents a composition of filters by a logical AND operation.
type CompositeFilter struct {
	filters []Filter
	negated bool
}

// Creates a new [CompositeFilter] with filters need to be AND'ed.
func NewComposite(filters ...Filter) *CompositeFilter {
	return &CompositeFilter{filters: filters}
}

// Creates a new [CompositeFilter] with filters need to be AND'ed.
//
// An alternate name to the [NewComposite].
func And(filters ...Filter) *CompositeFilter {
	return &CompositeFilter{filters: filters}
}

// Negates the result of AND.
func (f *CompositeFilter) Not() Filter {
	f.negated = !f.negated
	return f
}

// Chains the current filter with a new [CompositeFilter] (by currentFilter AND otherFilters mapped with AND).
func (f *CompositeFilter) And(otherFilters ...Filter) Filter {
	return CombineFilters(NewComposite, f, otherFilters)
}

// Chains the current filter with a new [EitherFilter] (by currentFilter OR otherFilters mapped with OR).
func (f *CompositeFilter) Or(otherFilters ...Filter) Filter {
	return CombineFilters(NewEither, f, otherFilters)
}

// Evaluates the filter by sequentially evaluating all child filters, chaining everything via logical AND.
//
// If any child filter fails, the result of the function is false.
func (f *CompositeFilter) Eval(input map[FieldDescriptor]any) bool {
	result := true
	for _, filter := range f.filters {
		if !filter.Eval(input) {
			result = false
			break
		}
	}
	if f.negated {
		result = !result
	}
	return result
}
