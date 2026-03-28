package main

import (
	"log"
	"mcp-server-go/internal/setup"
	"net/http"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	httpServer := &http.Server{
		Addr: ":8000",
	}
	mcpServer := server.NewMCPServer("Air-Conditioner-Manager", "1.0.0")

	setup.Setup(httpServer, mcpServer)

	//	log.Printf("Starting MCP server...")
	//	server.ServeStdio(mcpServer)

	log.Printf("Starting HTTP server...")
	log.Fatal(httpServer.ListenAndServe())
}
