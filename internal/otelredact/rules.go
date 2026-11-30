package otelredact

import "regexp"

// The rules deploy/otel/collector.yaml applies, as data: one list per decision, so the
// collector and Livy's own receiver remove the same things. redact_test.go reads
// collector.yaml and fails when the two drift apart.

const claudeService = "claude-code"

var (
	// Identity: who the person is and which machine they used, on every attribute set.
	identityPrefix = regexp.MustCompile(`^(user|enduser|host|process)\.`)
	identityKeys   = keySet("organization.id", "identity.source", "workspace.host_paths", "cwd")

	// Claude Code's attributes kept on log records, data points, exemplars, spans, span events and
	// span links: the keys real Claude Code exports and documents, without free text (prompts,
	// responses, tool input and parameters, error messages, paths, commands, raw bodies) or a
	// program path (bash_argv0). A key Claude Code adds later is dropped until it is listed here.
	claudeKeep = keySet(
		"additional_context_chars", "agent.name", "agent.source", "agent_id", "agent_path_count", "agent_type",
		"anthropic.custom_base_url", "anthropic.mcp.server.name", "anthropic.plan", "anthropic.provider",
		"app.entrypoint", "app.version", "appearance_id", "artifacts_deleted", "attempt", "bash_command_class",
		"body_length", "body_truncated", "cache_creation_1h_tokens", "cache_creation_5m_tokens",
		"cache_creation_tokens", "cache_read_tokens", "ccr.session.id", "classifier_verdict", "client_request_id",
		"command_name", "command_path_count", "command_source", "cost_usd", "cost_usd_micros", "decision",
		"decision_source", "decision_type", "delivery.mode", "duration_ms", "effort", "enabled_via",
		"enabled_via_override", "engineer.handle", "error.type", "error_class", "error_code", "error_count",
		"error_type", "event.name", "event.sequence", "event.timestamp", "event_origin", "event_origin_server",
		"event_type", "files_past_cutoff", "files_retained_fresh", "final_model", "first_content_ms",
		"gen_ai.conversation.id", "gen_ai.operation.name", "gen_ai.provider.name", "gen_ai.request.model",
		"gen_ai.response.id", "gen_ai.response.model", "gen_ai.system", "gen_ai.tool.call.id", "gen_ai.tool.name",
		"gen_ai.usage.cache_read.input_tokens", "gen_ai.usage.cache_write.input_tokens",
		"gen_ai.usage.input_tokens", "gen_ai.usage.output_tokens", "has_category", "has_explanation", "has_hooks",
		"has_mcp", "history_entries_pruned", "hook_event", "hook_name", "hook_source", "hook_type",
		"host_owned_mcp", "initial_user_message_chars", "input_tokens", "interaction.duration_ms",
		"interaction.sequence", "invocation_trigger", "is_async", "is_built_in", "is_plugin", "language",
		"link.type", "llm_request.context", "managed_only", "managed_settings.helper.applied",
		"managed_settings.helper.state", "managed_settings.source_behavior", "managed_settings.trigger",
		"marketplace.name", "mcp_server.name", "mcp_server_scope", "mcp_tool.name", "mention_type", "message.id",
		"message.uuid", "model", "model_swapped", "num_blocking", "num_cancelled", "num_hooks",
		"num_non_blocking_error", "num_outputs_persisted", "num_success", "output_tokens", "parent.source",
		"parent_agent_id", "period_days", "permission_mode", "plugin.name", "plugin.scope", "plugin_id_hash",
		"post_tokens", "pre_tokens", "prompt.id", "prompt_length", "query_source", "query_source_safe",
		"queued_sends", "request_body_id", "request_id", "response.has_tool_call", "response_length", "result",
		"result_tokens", "safe_mode", "server_fallback_hop", "server_scope", "session.id", "session_files_deleted",
		"skill.name", "skill.source", "skill_path_count", "source", "span.type", "speed", "start_type", "status",
		"status_code", "stdout_chars", "stop_reason", "success", "survey_type", "system_message_chars",
		"terminal.type", "tool_input_size_bytes", "tool_name", "tool_name_safe", "tool_result_size_bytes",
		"tool_source", "tool_use_id", "total_duration_ms", "total_tokens", "total_tool_uses",
		"transcripts_deleted", "transcripts_exempted_desktop", "transport_type", "trigger", "ttft_ms", "type",
		"used_default", "user_prompt_length", "vcs.provider.name", "vcs.ref.head.revision", "vcs.ref.head.type",
		"workflow.run_id",
	)

	// A Claude Code log body is kept only when it is an event name.
	claudeBody = regexp.MustCompile(`^claude_code\.[a-z0-9_.]+$`)

	// The only Claude Code span event kept: tool output and exception events carry text.
	claudeEventKeep = "gen_ai.request.attempt"

	// A span event name that is not an identifier may be a formatted message: replaced.
	eventName = regexp.MustCompile(`^[A-Za-z0-9_.:-]+$`)

	// Every client but Claude Code (Codex, today) keeps only these attributes.
	foreignLogKeep = keySet(
		"event.name", "event.kind", "event.timestamp", "conversation.id", "app.version", "auth_mode", "originator",
		"terminal.type", "model", "slug", "duration_ms", "http.response.status_code", "attempt", "endpoint",
		"success", "input_token_count", "output_token_count", "cached_token_count", "cache_write_token_count",
		"reasoning_token_count", "tool_token_count", "ttft_ms", "service_tier", "model_reasoning_effort",
		"tool_name", "tool_namespace", "call_id", "tool_result_seq", "output_truncated", "decision", "source",
		"prompt_length", "provider_name", "reasoning_effort", "reasoning_summary", "context_window",
		"auto_compact_token_limit", "approval_policy", "sandbox_policy", "startup.phase", "startup.status",
		"turn.id", "usage.estimated_usd", "turn.interrupted", "speed",
	)
	foreignSpanKeep = keySet(
		"aborted", "allow_provider_model_fallback", "api.path", "app_server.api_version", "app_server.client_name",
		"app_server.client_version", "app_server.connection_id", "apps_enabled", "build_mode", "busy_ns",
		"call_id", "catalog_entries", "catalog_entry_count", "cell.id", "code.line.number", "code.module.name",
		"codex.op", "codex.request.reasoning_effort", "codex.response.receive_wait_ms", "codex.tool.phase",
		"codex.turn.phase", "codex.turn.reasoning_effort", "codex.turn.token_usage.cache_write_input_tokens",
		"codex.turn.token_usage.cached_input_tokens", "codex.turn.token_usage.input_tokens",
		"codex.turn.token_usage.non_cached_input_tokens", "codex.turn.token_usage.output_tokens",
		"codex.turn.token_usage.reasoning_output_tokens", "codex.turn.token_usage.total_tokens",
		"codex.usage.reasoning_output_tokens", "codex.usage.total_tokens", "configuration_pending",
		"connector_count", "conversation.id", "dynamic_tool_count", "environment_count", "environment_id",
		"exit_signaled", "gen_ai.usage.cache_read.input_tokens", "gen_ai.usage.cache_write.input_tokens",
		"gen_ai.usage.input_tokens", "gen_ai.usage.output_tokens", "http.method", "http.request.method",
		"http.response.status_code", "idle_ns", "input_count", "item_count", "max_total", "mcp.method", "mode",
		"model", "model.provided", "non_blocking", "outcome", "output_closed", "phase", "plugins_enabled",
		"provider", "refresh_strategy", "remote", "remote_plugin_enabled", "root_count", "rpc.method",
		"rpc.request_id", "rpc.system", "rpc.transport", "runtime_tool_call_id", "sandboxed", "search_info_count",
		"selected_skill_count", "server.address", "server.port", "server_name", "session_init.ephemeral",
		"session_init.required_mcp_server_count", "stop_reason", "submission.id", "target", "thread.id",
		"thread.name", "thread_id", "thread_start.dynamic_tool_count", "thread_start.experimental_raw_events",
		"tool_name", "tool_source", "tool_spec_count", "transport", "turn.has_metadata_header", "turn.id",
		"turn_id", "unified_exec_process_id", "user_input_count", "websocket.warmup", "wire_api",
	)
	foreignEventKeep = keySet(
		"event.name", "event.kind", "event.timestamp", "level", "target", "conversation.id", "app.version",
		"auth_mode", "originator", "terminal.type", "model", "slug", "duration_ms", "http.response.status_code",
		"attempt", "endpoint", "success", "input_token_count", "output_token_count", "cached_token_count",
		"cache_write_token_count", "reasoning_token_count", "tool_token_count", "ttft_ms", "service_tier",
		"model_reasoning_effort", "tool_name", "tool_namespace", "call_id", "tool_result_seq", "output_truncated",
		"decision", "source", "prompt_length", "provider_name", "reasoning_effort", "reasoning_summary",
		"context_window", "auto_compact_token_limit", "approval_policy", "sandbox_policy", "startup.phase",
		"startup.status", "turn.id", "usage.estimated_usd", "turn.interrupted", "speed",
	)
	foreignPointKeep = keySet(
		"active", "actual_store", "after_prewarm", "app.version", "auth_mode", "backend", "bundle_shape", "cache",
		"candidate_set_truncated", "catalog_surface", "checker", "command_category", "config_use_memories",
		"credential_kind", "current_item_type", "db", "dependency", "error_kind", "event", "exposure",
		"fallback_reason", "feature_enabled", "format", "has_citations", "has_deny_globs", "incremental_tools",
		"is_git", "is_worktree", "kind", "method", "mode", "model", "multiple_hard_links", "multiple_write_roots",
		"operation", "originator", "outcome", "phase", "previous_item_type", "product_sku", "query_truncated",
		"read_allowed", "read_progress", "reason", "result", "sandbox", "sandbox_policy", "secure_outcome",
		"selected_store", "server_kind", "session_source", "shell_snapshot_mode", "source", "stage", "state",
		"status", "storage_phase", "store_mode", "success", "target_resolution_changed", "tmp_mem_enabled",
		"token_type", "tool", "tool_mode", "trigger", "tty", "version",
	)
)

func keySet(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}
