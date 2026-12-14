package wire

import "encoding/json"

// Over is the call with fields laid over its params: each field replaces the params' key of the
// same name. The CLI lays the caller's credential and the governance flags over a write with it.
func (c Call[R]) Over(fields map[string]json.RawMessage) Call[R] {
	return Call[R]{method: c.method, params: overlaidParams{params: c.params, fields: fields}}
}

// overlaidParams is a call's params with fields laid over them.
type overlaidParams struct {
	params any
	fields map[string]json.RawMessage
}

// MarshalJSON encodes the params as an object and replaces each key the overlay names. Params a
// method does not take encode as an object of the overlay alone.
func (o overlaidParams) MarshalJSON() ([]byte, error) {
	merged := map[string]json.RawMessage{}
	if o.params != nil {
		data, err := json.Marshal(o.params)
		if err != nil {
			return nil, err
		}
		if string(data) != "null" {
			if err := json.Unmarshal(data, &merged); err != nil {
				return nil, err
			}
		}
	}
	for key, value := range o.fields {
		merged[key] = value
	}
	return json.Marshal(merged)
}
