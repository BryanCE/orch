package wire

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// Line is a typed line the daemon sends to a client.
type Line interface {
	isLine()
}

type ReplyLine orchd.ServerLineReply
type ErrorLine orchd.ServerLineError
type EventLine orchd.SubscribeEventsLineEvent
type DeliveryLine orchd.ServerLineDelivery
type MonitorLine orchd.WatchLineMonitor
type SnapshotRequiredLine orchd.WatchLineSnapshotRequired
type ScreenLine orchd.ServerLineScreen

func (ReplyLine) isLine()            {}
func (ErrorLine) isLine()            {}
func (EventLine) isLine()             {}
func (DeliveryLine) isLine()          {}
func (MonitorLine) isLine()           {}
func (SnapshotRequiredLine) isLine() {}
func (ScreenLine) isLine()             {}
