package order

import "fmt"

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
		err := listener.Notify(event)
		if err != nil {
			errors = append(errors, err)
		}
	}

	return errors
}

func (o *Order) Subscribe(listener OrderListener) error {
	id := listener.GetId()
	if _, ok := o.subscribers[id]; ok {
		return fmt.Errorf("ID %d is already subscribed", id)
	}

	o.subscribers[id] = listener
	return nil
}

func (o *Order) Unsubscribe(listener OrderListener) error {
	id := listener.GetId()
	if _, ok := o.subscribers[id]; !ok {
		return fmt.Errorf("ID %d is not subscribed", id)
	}

	delete(o.subscribers, id)
	return nil
}
