package grfilt

// Represents the smallest unit of a filter - a pair of a requested field and a predicate
type FilterItem[T any] struct {
	fieldName                 FieldDescriptor
	fn                        func(T) bool
	negated                   bool
	returnTrueIfFieldNotFound bool
}

// Creates a new general filter. fieldName is used to look up for the input value.
func NewFilter[T any](fieldName FieldDescriptor, fn func(value T) bool) *FilterItem[T] {
	return &FilterItem[T]{
		fieldName:                 fieldName,
		fn:                        fn,
		returnTrueIfFieldNotFound: false,
	}
}

// WithMissingFieldBehavior sets whether the filter succeeds if the field is not found.
// If true, treats the filter as optional. If false, treats it as required.
func (fi *FilterItem[T]) WithMissingFieldBehavior(returnTrue bool) *FilterItem[T] {
	fi.returnTrueIfFieldNotFound = returnTrue
	return fi
}

// Negates the result of the filter.
func (fi *FilterItem[T]) Not() Filter {
	fi.negated = !fi.negated
	return fi
}

// Chains the current filter with a new [CompositeFilter] (by currentFilter AND otherFilters mapped with AND).
func (fi *FilterItem[T]) And(otherFilters ...Filter) Filter {
	return CombineFilters(NewComposite, fi, otherFilters)
}

// Chains the current filter with a new [EitherFilter] (by currentFilter OR otherFilters mapped with OR).
func (fi *FilterItem[T]) Or(otherFilters ...Filter) Filter {
	return CombineFilters(NewEither, fi, otherFilters)
}

// Evaluates the filter by a call to the predicate.
//
// If an input field is not found, then result is determined by the [FilterItem.returnTrueIfFieldNotFound]. Otherwise, the result of the predicate is used.
func (fi *FilterItem[T]) Eval(input map[FieldDescriptor]any) bool {
	val, ok := input[fi.fieldName].(T)
	if !ok {
		return fi.returnTrueIfFieldNotFound
	}

	result := fi.fn(val)
	if fi.negated {
		result = !result
	}
	return result
}
