package orchd

import "fmt"

// ExpectNotifyEvent reads the variant V of a notify event. Any other variant is an error: a caller that
// expects one variant names it once and fails on the rest.
func ExpectNotifyEvent[V NotifyEventVariant](event NotifyEvent) (V, error) {
	var want V
	variant, err := event.Variant()
	if err != nil {
		return want, err
	}
	switch typed := variant.(type) {
	case V:
		return typed, nil
	}
	return want, fmt.Errorf("a notify event holds %T, not %T", variant, want)
}

// ExpectPeerDriveResult reads the variant V of a linked host's drive answer. Any other variant is a refusal.
func ExpectPeerDriveResult[V PeerDriveResultVariant](answer PeerDriveResult) (V, error) {
	var want V
	variant, err := answer.Variant()
	if err != nil {
		return want, err
	}
	switch typed := variant.(type) {
	case V:
		return typed, nil
	}
	return want, fmt.Errorf("a linked host answered %T, not %T", variant, want)
}
