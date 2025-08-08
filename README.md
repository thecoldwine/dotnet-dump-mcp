# dotnet-dump-mcp

This is a take on MCP for dotnet-dump tool. Specifically for the `dotnet-dump analyze` command.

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
          "--mount", "type=bind,src=/Users/mikhail.aksenov/workspace,dst=/workspace",
          "mcp/git"
        ]
      }
    }
  }
}
```
