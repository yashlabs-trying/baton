# MCP architectural recommendation

**Recommendation: keep MCP external for now (option A).** Evidence: MCP works through an independent client; Baton adds no MCP value; native MCP would duplicate agent-framework/tool-executor responsibilities and add session/auth/transport complexity. A small optional adapter may be considered only if customers require MCP termination at the gateway and can demonstrate token/call savings. No evidence of such savings exists.
