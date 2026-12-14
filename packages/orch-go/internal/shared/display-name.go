package shared

// DisplayName is the name, or the key when there is none.
func DisplayName(name *string, key string) string {
	if name != nil {
		return *name
	}
	return key
}
