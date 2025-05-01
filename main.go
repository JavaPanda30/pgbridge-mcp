package main

import (
	"fmt"
	"log"

	"example.com/tools"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
    s := server.NewMCPServer("DB_postgres_server", "1.0.0")

    tools.AddDBQueryTool(s)
    tools.AddGetSchemaTool(s)
	log.Println("Starting the server...")
    if err := server.ServeStdio(s); err != nil {
        fmt.Printf("Server error: %v\n", err)
    }
}
