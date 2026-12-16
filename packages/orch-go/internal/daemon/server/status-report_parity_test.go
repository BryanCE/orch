package server_test

func normalizeStatusReportDispatch(value any) any {
	switch item := value.(type) {
	case []any:
		for i, child := range item {
			item[i] = normalizeStatusReportDispatch(child)
		}
		return item
	case map[string]any:
		for key, child := range item {
			if key == "dispatchId" && child != nil {
				item[key] = "<id>"
			} else {
				item[key] = normalizeStatusReportDispatch(child)
			}
		}
		return item
	default:
		return value
	}
}
