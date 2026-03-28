package setup

import (
	"mcp-server-go/internal/air"
	"mcp-server-go/internal/mcp"
	"mcp-server-go/internal/red"
	"mcp-server-go/internal/rest"
	"net/http"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func Setup(httpServer *http.Server, mcpServer *server.MCPServer) {
	airManager := air.NewAirManagerService(air.NewStatus(), red.Emitter{})
	airHttpController := rest.NewAirController(airManager)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /air/on", airHttpController.HandlerOn)
	mux.HandleFunc("GET /air/status", airHttpController.GetStatus)
	mux.HandleFunc("PATCH /air/settings", airHttpController.HandlerChange)
	mux.HandleFunc("POST /air/off", airHttpController.HandlerOff)
	httpServer.Handler = mux

	airMcpHandler := mcp.NewAirMCPHandler(airManager)
	mcpServer.AddTool(mcplib.NewTool("get_status",
		mcplib.WithDescription("Retorna o estado atual do ar-condicionado"),
	), airMcpHandler.HandleGetStatus)
	mcpServer.AddTool(mcplib.NewTool("turn_on",
		mcplib.WithDescription("Liga o ar-condicionado e define modo/velocidade."),
		mcplib.WithNumber("air_mode", mcplib.Description("Modo de ventilação (1 a 3)")),
		mcplib.WithNumber("air_speed", mcplib.Description("Velocidade da ventilação (1 a 3)")),
	), airMcpHandler.HandleChange)
	mcpServer.AddTool(mcplib.NewTool("change_settings",
		mcplib.WithDescription("Alterar modo/velocidade do ar-condicionado."),
		mcplib.WithNumber("air_mode", mcplib.Description("Modo de ventilação (1 a 3)")),
		mcplib.WithNumber("air_speed", mcplib.Description("Velocidade da ventilação (1 a 3)")),
	), airMcpHandler.HandleTurnOn)
	mcpServer.AddTool(mcplib.NewTool("turn_off",
		mcplib.WithDescription("Desliga o ar-condicionado"),
	), airMcpHandler.HandleTurnOff)
}
