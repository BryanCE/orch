package server_test

func normalizeStatePidValue(value any) any {
	switch item := value.(type) {
	case []any:
		for i, child := range item {
			item[i] = normalizeStatePidValue(child)
		}
		return item
	case map[string]any:
		for key, child := range item {
			if key == "pid" && child != nil {
				item[key] = "<pid>"
			} else {
				item[key] = normalizeStatePidValue(child)
			}
		}
		return item
	default:
		return value
	}
}
