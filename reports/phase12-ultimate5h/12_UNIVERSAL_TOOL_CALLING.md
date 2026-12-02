# Universal tool calling

Five models x three prompts: multiline file creation, weather selection, and no-tool text. All 30 requests returned HTTP 200; 15/15 direct/Baton tool-call pairs matched exactly. All multiline outputs decoded to actual newline characters. No tool was executed externally; this measures generation/protocol behavior, not task execution.
