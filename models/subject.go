package models

type Observer interface {
	Update([]byte)
	GetID() string
}

type Subject interface {
	register(Observer)
	deregister(Observer)
	notifyAll()
}
