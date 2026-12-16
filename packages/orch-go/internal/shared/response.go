package shared

import (
	"errors"
	"io"
)

// CloseWithError closes a response body and joins its error with the request error.
func CloseWithError(err error, body io.Closer) error {
	return errors.Join(err, body.Close())
}
