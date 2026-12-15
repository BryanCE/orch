package apigen

// extensionMap returns the extension map of a schema or a schema reference, made on the first use.
func extensionMap(extensions *map[string]any) map[string]any {
	if *extensions == nil {
		*extensions = map[string]any{}
	}
	return *extensions
}

// setExtension gives a schema or a schema reference one extension. It makes the map on the first use.
func setExtension[V bool | string | float64](extensions *map[string]any, key string, value V) {
	extensionMap(extensions)[key] = value
}

// setGoImport gives a schema or a schema reference the x-go-type-import extension for path. oapi-codegen
// reads that extension as a map, so it is written as one.
func setGoImport(extensions *map[string]any, path string) {
	extensionMap(extensions)["x-go-type-import"] = map[string]any{"path": path}
}
