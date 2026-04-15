package air

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockRED struct {
	Senders []int
}

func (m *MockRED) Send(a int) {
	m.Senders = append(m.Senders, a)
}

func initService(t *testing.T) (AirManager, *MockRED) {
	mockRED := &MockRED{}
	return NewAirManagerService(NewStatus(), mockRED), mockRED
}

func TestAirManager_test1(t *testing.T) {
	airManager, mockRED := initService(t)

	t.Run("Should not change the mode and speed when the air off", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.Change(AirModeDehumidify, AirSpeedHigh)
		assert.Equal(t, AirModeVentilate, airManager.GetStatus().Mode)
		assert.Len(t, mockRED.Senders, 0)
	})

	t.Run("Should on the air with config default", func(t *testing.T) {
		airManager.On(0, 0)
		assert.Equal(t, true, airManager.GetStatus().PowerOn)
		assert.Equal(t, 100, mockRED.Senders[0])
	})

	t.Run("Should not on when the air always on", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.On(0, 0)
		assert.Equal(t, true, airManager.GetStatus().PowerOn)
		assert.Len(t, mockRED.Senders, 0)
	})

	t.Run("Should not change the mode when the mode entered always", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.Change(AirModeVentilate, AirSpeedLow)
		assert.Equal(t, AirModeVentilate, airManager.GetStatus().Mode)
		assert.Len(t, mockRED.Senders, 0)
	})

	t.Run("Should change the mode and speed", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.Change(AirModeDehumidify, AirSpeedHigh)
		assert.Equal(t, AirModeDehumidify, airManager.GetStatus().Mode)
		assert.Equal(t, AirSpeedHigh, airManager.GetStatus().Speed)
		assert.Len(t, mockRED.Senders, 4)
	})

	t.Run("Should off the air", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.Off()
		assert.Equal(
			t,
			[]int{101, 102, 100},
			mockRED.Senders,
		)
	})

	t.Run("Should not off the air when always", func(t *testing.T) {
		mockRED.Senders = []int{}

		airManager.Off()
		assert.Len(t, mockRED.Senders, 0)
	})
}
