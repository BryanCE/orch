package parity

var ErrorResultOf = errorResultOf

// Mismatch is mismatch for any value, so a test can name it without an instantiation.
func Mismatch[T any](call Call, got T) string {
	return mismatch(call, got)
}
