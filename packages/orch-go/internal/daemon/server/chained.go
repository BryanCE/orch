// Package server contains daemon server helpers.
package server

import "fmt"

// RefuseChained rejects a linked host asking this orchd to reach another host.
func RefuseChained(peerPresent bool, host string) error {
	if peerPresent {
		return fmt.Errorf("a linked host's orchd cannot ask this one to reach %s", host)
	}
	return nil
}
