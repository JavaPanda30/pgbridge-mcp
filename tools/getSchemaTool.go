package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/viper"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// AddGetSchemaTool adds a tool to get database schema
func AddGetSchemaTool(s *server.MCPServer) {
	tool := mcp.NewTool("getschema",
		mcp.WithDescription("Get the schema of the connected database"),
	)
	s.AddTool(tool, handleGetSchemaTool)
}

// handleGetSchemaTool fetches the schema of the database
func handleGetSchemaTool(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	return getSchema()
}

// getSchema retrieves the schema information from the database
func getSchema() (*mcp.CallToolResult, error) {
	// Open the database connection
	connStr := viper.GetString("DB_CONN_STRING")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %v", err)
	}
	defer db.Close()

	// Query to get the schema
	rows, err := db.Query(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
	`)
	if err != nil {
		return nil, fmt.Errorf("error fetching schema: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("error scanning row: %v", err)
		}
		tables = append(tables, tableName)
	}

	// Prepare schema response
	schema := make(map[string]interface{})
	for _, table := range tables {
		columns, err := getTableColumns(table, db)
		if err != nil {
			return nil, err
		}
		schema[table] = columns
	}

	// Convert schema to JSON format
	schemaJSON, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("error marshalling schema to JSON: %v", err)
	}

	// Return the JSON schema wrapped in TextContent
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(schemaJSON), // Sending the JSON schema as text
			},
		},
	}, nil
}

// getTableColumns retrieves the columns of a specific table
func getTableColumns(table string, db *sql.DB) ([]string, error) {
	rows, err := db.Query(`
		SELECT column_name
		FROM information_schema.columns
		WHERE table_name = $1
	`, table)
	if err != nil {
		return nil, fmt.Errorf("error fetching columns for table %s: %v", table, err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var columnName string
		if err := rows.Scan(&columnName); err != nil {
			return nil, fmt.Errorf("error scanning column: %v", err)
		}
		columns = append(columns, columnName)
	}

	return columns, nil
}
