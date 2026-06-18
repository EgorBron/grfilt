package grfilt

// Combines two array of filters into a target one
func CombineFilterArrays[T Filter](newf func(...Filter) T, existing []Filter, additional []Filter) T {
	allFilters := make([]Filter, 0, len(existing)+len(additional))
	allFilters = append(allFilters, existing...)
	allFilters = append(allFilters, additional...)
	return newf(allFilters...)
}

// Combines the passed filter with an array of others into a target one
func CombineFilters[T Filter](newf func(...Filter) T, existing Filter, additional []Filter) T {
	allFilters := make([]Filter, 0, len(additional)+1)
	allFilters = append(allFilters, existing)
	allFilters = append(allFilters, additional...)
	return newf(allFilters...)
}

// Negates the passed filter. Does the same as the [Filter.Not].
func Not(original Filter) Filter {
	return original.Not()
}
