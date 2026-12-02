# MCP compatibility and limitations

- **Baton has no native MCP client/server/transport implementation** in the frozen source.
- Composio session creation returned an MCP endpoint: `https://backend.composio.dev/tool_router/<session>/mcp`.
- No MCP protocol handshake, tool list/call, notification, cancellation or reconnect test was executed. Mark **NOT TESTED**.
- Any MCP workflow would be harness-mediated, not Baton capability.
- Native MCP support is not justified by this evidence; it would add tool-runtime responsibility to an inference gateway.
