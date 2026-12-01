# MCP protocol validation

Using the Composio session MCP URL with `x-api-key`:

| Step | Result |
|---|---|
| initialize | 200, protocolVersion `2025-06-18`, tools capability |
| notifications/initialized | accepted |
| tools/list | 200, 6 meta tools |
| tools/call `COMPOSIO_SEARCH_TOOLS` | 200, returned GitHub tool candidates |
| tools/call external GitHub | not found as a direct MCP tool; via multi-execute blocked by no connection |

No Baton code was involved. MCP client/server behavior belongs to Composio/harness. No native Baton MCP.
