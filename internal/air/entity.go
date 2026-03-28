package air

type AirMode int

const (
	AirModeVentilate  AirMode = 3
	AirModeCold       AirMode = 1
	AirModeDehumidify AirMode = 2
)

type AirSpeed int

const (
	AirSpeedHigh    AirSpeed = 3
	AirSpeedRegular AirSpeed = 2
	AirSpeedLow     AirSpeed = 1
)

type AirStatus struct {
	PowerOn   bool     `json:"powerOn"`
	Mode      AirMode  `json:"airMode"`
	Speed     AirSpeed `json:"airSpeed"`
	Oscillate bool     `json:"oscillate"`
}

func NewStatus() *AirStatus {
	return &AirStatus{
		PowerOn:   false,
		Mode:      AirModeVentilate,
		Speed:     AirSpeedLow,
		Oscillate: false,
	}
}

func NewStatusWithArgs(
	powerOn bool,
	mode AirMode,
	speed AirSpeed,
	oscillate bool,
) *AirStatus {
	return &AirStatus{
		PowerOn:   powerOn,
		Mode:      mode,
		Speed:     speed,
		Oscillate: oscillate,
	}
}
