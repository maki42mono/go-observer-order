package listener

import (
	"fmt"

	"github.com/maki42mono/go-observer-order/order"
)

type EmailNotifier struct {
}

func (e *EmailNotifier) Notify(o *order.OrderEvent) error {
	fmt.Printf("Order %d status changed: %s -> %s", o.GetId(), o.GetOldStatus(), o.GetNewStatus())

	return nil
}
