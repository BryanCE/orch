package notify

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// PostWebhook posts a notification payload to a webhook and reports whether it answered with a success status.
func PostWebhook(ctx context.Context, url, contentType, body string, timeout time.Duration) (delivered bool, err error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		return false, err
	}
	request.Header.Set("Content-Type", contentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	return response.StatusCode >= 200 && response.StatusCode < 300, nil
}
