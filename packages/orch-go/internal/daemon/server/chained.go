// Package server contains daemon server helpers.
package server

import "fmt"

// refuseChained rejects a linked host asking this orchd to reach another host.
func refuseChained(peerPresent bool, host string) error {
	if peerPresent {
		return fmt.Errorf("a linked host's orchd cannot ask this one to reach %s", host)
	}
	return nil
}
