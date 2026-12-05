package reliability

// FailureClass separates observable failure origins. It never asserts anything
// about hidden model intent.
type FailureClass string

const (
	ClassGateway     FailureClass = "gateway"
	ClassBackend     FailureClass = "backend"
	ClassProtocol    FailureClass = "protocol"
	ClassModelOutput FailureClass = "model_output"
	ClassToolExec    FailureClass = "tool_execution"
	ClassClient      FailureClass = "client"
	ClassUnknown     FailureClass = "unknown"
)

// ClassifyCode maps a typed error code to a failure class. Codes are Baton's
// own; unknown upstream codes fall back to backend because they arrived from the
// upstream protocol boundary.
func ClassifyCode(code string) FailureClass {
	switch code {
	case "rate_limit_exceeded", "concurrency_limit_exceeded", "overloaded", "request_too_large", "invalid_request",
		"unsupported_media_type", "invalid_api_key", "tool_not_allowed",
		"session_turn_budget_exhausted", "session_duration_budget_exhausted",
		"session_token_budget_exhausted", "session_repeat_budget_exhausted":
		return ClassGateway
	case "canceled", "client_canceled", "client_disconnected":
		return ClassClient
	case "backend_unreachable", "backend_unhealthy", "backend_read_error", "backend_stream_error",
		"backend_error", "timeout":
		return ClassBackend
	case "backend_bad_json", "backend_bad_chunk", "upstream_error":
		return ClassProtocol
	case "truncated_tool_call", "invalid_tool_call", "schema_invalid", "missing_arguments",
		"missing_tool_name", "unknown_tool", "invalid_arguments_json", "no_calls",
		"tool_calls_forbidden", "tool_choice_violation", "parallel_tool_calls_disabled",
		"too_many_tool_calls", "tool_call_too_large", "buffer_limit_exceeded",
		"unexpected_token", "unexpected_end", "invalid_json":
		return ClassModelOutput
	case "tool_execution_failed":
		return ClassToolExec
	case "":
		return ClassUnknown
	default:
		return ClassBackend
	}
}
