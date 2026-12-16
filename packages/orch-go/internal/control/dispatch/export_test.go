package dispatch

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

var Answer = answer
var Invoke = invoke
var RunAdapterCommand = runAdapterCommand

func BridgeDelivery[Message bridgeMessage](id string, message Message, from func(*orchd.BridgeMessage, Message) error) (orchd.BridgeDelivery, error) {
	return bridgeDelivery(id, message, from)
}
