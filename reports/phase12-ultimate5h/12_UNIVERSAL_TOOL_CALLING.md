# Universal tool calling

Five models x three prompts (multiline file, weather tool, no-tool) through Direct and Baton. All 30 requests returned HTTP 200; the 15 Direct/Baton pairs had **identical tool-call names and arguments**. The multiline content decoded to actual newlines on all five models. No tool was executed externally; this is generation/protocol evidence only.
