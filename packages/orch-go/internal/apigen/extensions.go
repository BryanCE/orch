package apigen

// extensionSet is kin-openapi's extension map of a schema or a schema reference.
type extensionSet = map[string]any

// extensionMap returns the extension map of a schema or a schema reference, made on the first use.
func extensionMap(set *extensionSet) extensionSet {
	if *set == nil {
		*set = extensionSet{}
	}
	return *set
}

// setExtension gives a schema or a schema reference one extension. It makes the map on the first use.
func setExtension[V bool | string | float64](set *extensionSet, key string, value V) {
	extensionMap(set)[key] = value
}

// setGoImport gives a schema or a schema reference the x-go-type-import extension for path. oapi-codegen
// reads that extension as a map, so it is written as one.
func setGoImport(set *extensionSet, path string) {
	extensionMap(set)["x-go-type-import"] = extensionSet{"path": path}
}
