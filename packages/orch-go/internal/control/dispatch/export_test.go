package dispatch

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var Answer = answer
var Invoke = invoke
var RunAdapterCommand = runAdapterCommand

func BridgeDelivery[Message bridgeMessage](id types.DeliveryId, message Message, from func(*orchd.BridgeMessage, Message) error) (orchd.BridgeDelivery, error) {
	return bridgeDelivery(id, message, from)
}
