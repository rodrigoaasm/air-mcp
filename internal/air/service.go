package air

type AirManagerService struct {
	status AirStatus
	red    RedEmitter
}

func NewAirManagerService(status *AirStatus, red RedEmitter) *AirManagerService {
	return &AirManagerService{
		status: *NewStatus(),
		red:    red,
	}
}

func (s *AirManagerService) changeMode(mode AirMode) {
	for mode != s.status.Mode {
		s.red.Send(101)
		if s.status.Mode < 3 {
			s.status.Mode += 1
		} else {
			s.status.Mode = AirModeCold
		}
	}
}

func (s *AirManagerService) changeSpeed(speed AirSpeed) {
	for speed != s.status.Speed {
		s.red.Send(110)
		if s.status.Speed < 3 {
			s.status.Speed += 1
		} else {
			s.status.Speed = AirSpeedLow
		}
	}
}

func (s AirManagerService) GetStatus() AirStatus {
	return s.status
}

func (s *AirManagerService) On(mode AirMode, speed AirSpeed) {
	if !s.status.PowerOn {
		s.status.PowerOn = true
		s.red.Send(100)
		s.Change(mode, speed)
	}
}

func (s *AirManagerService) Change(mode AirMode, speed AirSpeed) {
	if s.status.PowerOn {
		if mode > 0 {
			s.changeMode(mode)
		}

		if speed > 0 {
			s.changeSpeed(speed)
		}
	}
}

func (s *AirManagerService) Off() {
	if s.status.PowerOn {
		s.changeMode(AirModeVentilate)
		s.changeSpeed(AirSpeedLow)
		s.status.PowerOn = false
		s.red.Send(100)
	}
}
