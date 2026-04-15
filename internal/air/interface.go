package air

type RedEmitter interface {
	Send(int)
}

type AirManager interface {
	GetStatus() AirStatus
	On(mode AirMode, speed AirSpeed) error
	Change(mode AirMode, speed AirSpeed) error
	Off()
}
