package wire

import "encoding/json"

// Over is the call with fields laid over its params: each field replaces the params' key of the
// same name. The CLI lays the caller's credential and the governance flags over a write with it.
// The params are encoded here, once, so the overlaid call holds a plain object of raw fields.
func (c Call[R]) Over(fields map[string]json.RawMessage) (Call[R], error) {
	merged := map[string]json.RawMessage{}
	base, err := CallParams(c)
	if err != nil {
		return Call[R]{}, err
	}
	// Params a method does not take, or that encode as null, start from an empty object.
	if len(base) > 0 && string(base) != "null" {
		if err := json.Unmarshal(base, &merged); err != nil {
			return Call[R]{}, err
		}
	}
	for key, value := range fields {
		merged[key] = value
	}
	return Call[R]{method: c.method, params: merged}, nil
}
