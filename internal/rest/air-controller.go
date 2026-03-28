package rest

import (
	"encoding/json"
	"errors"
	"mcp-server-go/internal/air"
	"net/http"
)

type AirController struct {
	airManagerService *air.AirManagerService
}

func NewAirController(airManagerService *air.AirManagerService) AirController {
	return AirController{
		airManagerService: airManagerService,
	}
}

type AirRequest struct {
	Mode  *air.AirMode  `json:"airMode"`
	Speed *air.AirSpeed `json:"airSpeed"`
}

func (c AirController) GetStatus(w http.ResponseWriter, r *http.Request) {
	response := c.airManagerService.GetStatus()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func parseParans(req *AirRequest) (mode air.AirMode, speed air.AirSpeed, err error) {
	if req.Mode != nil {
		if *req.Mode > 3 {
			err = errors.New("air mode invalid (must be 1-3)")
		}
		mode = air.AirMode(mode)
	}

	if req.Speed != nil {
		if *req.Speed > 3 {
			err = errors.New("air speed invalid (must be 1-3).")
		}
		speed = air.AirSpeed(speed)
	}

	return
}

func (c AirController) HandlerOn(w http.ResponseWriter, r *http.Request) {
	var req AirRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Body invalid", http.StatusBadRequest)
		return
	}
	mode, speed, err := parseParans(&req)
	if err != nil {
		http.Error(w, "Body invalid", http.StatusBadRequest)
	}

	c.airManagerService.On(mode, speed)

	w.WriteHeader(http.StatusOK)
}

func (c AirController) HandlerChange(w http.ResponseWriter, r *http.Request) {
	var req AirRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Body invalid", http.StatusBadRequest)
		return
	}

	mode, speed, err := parseParans(&req)
	if err != nil {
		http.Error(w, "Body invalid", http.StatusBadRequest)
	}

	c.airManagerService.Change(mode, speed)

	w.WriteHeader(http.StatusOK)
}

func (c AirController) HandlerOff(w http.ResponseWriter, r *http.Request) {
	c.airManagerService.Off()
	w.WriteHeader(http.StatusOK)
}
