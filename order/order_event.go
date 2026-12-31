package order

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
