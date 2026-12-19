# pgbridge-mcp

An MCP (Model Context Protocol) server in Go that connects an LLM to a PostgreSQL database. It gives the model two tools: run a SQL query, and read the database schema.

## Tools

| Tool | Input | What it does |
|---|---|---|
| `dbquery` | `query` (string) | Runs the SQL query and returns the result |
| `getschema` | none | Returns the schema of the connected database |

The server talks over stdio, so any MCP client (Claude Desktop, Claude Code, Cursor and others) can launch it.

## Requirements

- Go 1.24 or newer
- A PostgreSQL database you can connect to

## Build

```bash
git clone https://github.com/JavaPanda30/pgbridge-mcp.git
cd pgbridge-mcp
go build -o pgbridge-mcp
```

## Configure

Set the connection string in the `DB_CONN_STRING` environment variable:

```bash
export DB_CONN_STRING="postgres://user:password@localhost:5432/mydb?sslmode=disable"
```

## Use with an MCP client

Example client config:

```json
{
  "mcpServers": {
    "pgbridge": {
      "command": "/path/to/pgbridge-mcp",
      "env": {
        "DB_CONN_STRING": "postgres://user:password@localhost:5432/mydb?sslmode=disable"
      }
    }
  }
}
```

`dbquery` runs whatever SQL it is given, so connect it as a read-only database user unless you want the model to be able to change data.

## Project structure

- `main.go`: starts the MCP server and registers the tools
- `tools/dbQueryTool.go`: the `dbquery` tool
- `tools/getSchemaTool.go`: the `getschema` tool

Built on [mcp-go](https://github.com/mark3labs/mcp-go).
