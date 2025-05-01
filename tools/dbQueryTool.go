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

// AddDBQueryTool adds a tool for querying a database
func AddDBQueryTool(s *server.MCPServer) {
	tool := mcp.NewTool("dbquery",
		mcp.WithDescription("Execute SQL query on the connected database"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("The SQL query to execute on the database"),
		),
	)
	s.AddTool(tool, handleDBQueryTool)
}

// handleDBQueryTool processes SQL queries and executes them
func handleDBQueryTool(ctx context.Context,request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	arguments := request.Params.Arguments
	query, ok := arguments["query"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid or missing query parameter")
	}

	return executeDBQuery(query)
}

// executeDBQuery executes a SQL query on the database
func executeDBQuery(query string) (*mcp.CallToolResult, error) {
	// Open database connection
	connStr := viper.GetString("DB_CONN_STRING")
    fmt.Print(connStr)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %v", err)
	}
	defer db.Close()

	// Execute the query
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error executing query: %v", err)
	}
	defer rows.Close()

	// Read the columns from the result set
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("could not retrieve columns: %v", err)
	}

	// Prepare to read rows into a map
	var results []map[string]interface{}
	for rows.Next() {
		// Create a slice for each column
		columnsData := make([]interface{}, len(columns))
		for i := range columnsData {
			columnsData[i] = new(interface{})
		}

		// Scan the row into the slice
		if err := rows.Scan(columnsData...); err != nil {
			return nil, fmt.Errorf("error scanning row: %v", err)
		}

		// Map the column names to their values
		rowMap := make(map[string]interface{})
		for i, col := range columns {
			val := *(columnsData[i].(*interface{}))
			rowMap[col] = val
		}
		results = append(results, rowMap)
	}

	// Convert results to JSON format
	resultJSON, err := json.Marshal(results)
	if err != nil {
		return nil, fmt.Errorf("error marshalling results to JSON: %v", err)
	}

	// Return the JSON results wrapped in TextContent
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: string(resultJSON), // Sending the JSON response as text
			},
		},
	}, nil
}
