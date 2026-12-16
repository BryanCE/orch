package shared

// CollectNonNil appends each non-nil result, stopping on the first error.
func CollectNonNil[T, R any](items []T, apply func(T) (*R, error)) ([]R, error) {
	collected := make([]R, 0)
	for _, item := range items {
		result, err := apply(item)
		if err != nil {
			return nil, err
		}
		if result != nil {
			collected = append(collected, *result)
		}
	}
	return collected, nil
}
