TOOLS = [
    {"type": "function", "function": {"name": "read_file", "description": "Read a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}},
                     "required": ["path"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "write_file", "description": "Create or overwrite a UTF-8 text file.",
      "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "content": {"type": "string"}},
                     "required": ["path", "content"], "additionalProperties": False}}},
    {"type": "function", "function": {"name": "list_files", "description": "List file paths.",
      "parameters": {"type": "object", "properties": {}, "additionalProperties": False}}},
]
