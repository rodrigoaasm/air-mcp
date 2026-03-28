package mcp

import (
	"context"
	"fmt"
	"mcp-server-go/internal/air"

	"github.com/mark3labs/mcp-go/mcp"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type AirMCPHandler struct {
	airManagerService *air.AirManagerService
	server            *server.MCPServer
}

func NewAirMCPHandler(service *air.AirManagerService) *AirMCPHandler {
	handler := &AirMCPHandler{
		airManagerService: service,
	}

	return handler
}

func (s *AirMCPHandler) HandleGetStatus(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	status := s.airManagerService.GetStatus()
	text := fmt.Sprintf("O ar-condicionado está atualmente: %+v", status)
	return mcp.NewToolResultText(text), nil
}

func (s *AirMCPHandler) HandleTurnOn(ctx context.Context, request mcplib.CallToolRequest) (*mcp.CallToolResult, error) {
	mode := request.GetInt("air_mode", 0)
	speed := request.GetInt("air_speed", 0)

	s.airManagerService.On(air.AirMode(mode), air.AirSpeed(speed))

	return mcp.NewToolResultText("Ar-condicionado ligado com as configurações aplicadas."), nil
}

func (s *AirMCPHandler) HandleChange(ctx context.Context, request mcplib.CallToolRequest) (*mcp.CallToolResult, error) {
	mode := request.GetInt("air_mode", 0)
	speed := request.GetInt("air_speed", 0)
	s.airManagerService.Change(air.AirMode(mode), air.AirSpeed(speed))

	return mcp.NewToolResultText("Ar-condicionado ligado com as configurações aplicadas."), nil
}

func (s *AirMCPHandler) HandleTurnOff(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	s.airManagerService.Off()
	return mcp.NewToolResultText("Ar-condicionado desligado com sucesso."), nil
}
