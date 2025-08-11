# dotnet-dump-mcp

This is a take on MCP for dotnet-dump tool. Specifically for the `dotnet-dump analyze` command.

Only one tool is available: `execute_command`.

This MCP opens dotnet dump as a separate process and maintains heap dump analyzer session.

## Build

```bash
docker built --platform=linux/amd64 -t dotnet-dump-mcp .
```

## Configuration

```json
{
  "mcp": {
    "servers": {
      "dotnet-dump": {
        "command": "docker",
        "args": [
          "run",
          "--rm",
          "-i",
          "--mount", "type=bind,src=/Users/username/workspace,dst=/workspace",
          "dotnet-dump-mcp"
        ]
      }
    }
  }
}
```

You can also run it locally, but mind that MacOS experience is mediocre and in general Docker is more stable.

1. Ensure `dotnet-dump` is in your path.
2. `go build`

```json
{
  "mcp": {
    "servers": {
      "dotnet-dump": {
        "command": "${path}/mcp"
      }
    }
  }
}
```
