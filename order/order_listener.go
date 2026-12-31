package order

type OrderListener interface {
	GetId() int
	Notify(*OrderEvent) error
}
