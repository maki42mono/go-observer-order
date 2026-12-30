package order

import "fmt"

type OrderStatus string

const (
	StatusNew       OrderStatus = "new"
	StatusPaid      OrderStatus = "paid"
	StatusShipped   OrderStatus = "shiped"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	id          int
	status      OrderStatus
	subscribers map[int]OrderListener
}

func (o *Order) GetId() int {
	return o.id
}

func (o *Order) SetStatus(status OrderStatus) []error {
	oldStatus := o.status
	o.status = status
	len := len(o.subscribers)
	errors := make([]error, 0, len)
	if oldStatus == status {
		return errors
	}

	if len == 0 {
		return errors
	}

	event := &OrderEvent{orderId: o.id, oldStatus: oldStatus, newStatus: status}
	for _, listener := range o.subscribers {
		err := listener.notify(event)
		if err != nil {
			errors = append(errors, err)
		}
	}

	return errors
}

func (o *Order) Subscribe(listener OrderListener) error {
	id := listener.getId()
	if _, ok := o.subscribers[id]; ok {
		return fmt.Errorf("ID %d is already subscribed", id)
	}

	o.subscribers[id] = listener
	return nil
}

func (o *Order) Unsubscribe(listener OrderListener) error {
	id := listener.getId()
	if _, ok := o.subscribers[id]; !ok {
		return fmt.Errorf("ID %d is not subscribed", id)
	}

	delete(o.subscribers, id)
	return nil
}

type OrderEvent struct {
	orderId   int
	oldStatus OrderStatus
	newStatus OrderStatus
}

func (o *OrderEvent) GetId() int {
	return o.orderId
}

func (o *OrderEvent) GetOldStatus() OrderStatus {
	return o.oldStatus
}

func (o *OrderEvent) GetNewStatus() OrderStatus {
	return o.newStatus
}

type OrderListener interface {
	getId() int
	notify(*OrderEvent) error
}
