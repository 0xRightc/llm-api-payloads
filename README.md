# LLM API Payloads

A curated, real-world wire-format archive of LLM provider APIs, Server-Sent Events (SSE) streams, and open-source chat client payloads.

When building multi-provider LLM proxies, SDKs, or protocol translators, official docs rarely capture every wire-level edge case—such as encrypted reasoning round-trips, thinking signatures, parameterless or parallel tool calls, native web search citations, or how chat frontends encode file attachments. This repository collects normalized, side-by-side payload samples across major providers and clients for reference, schema design, and adapter testing.

---

## Covered Providers & Clients

| Category | Directory | Protocol / Scope |
| :--- | :--- | :--- |
| **OpenAI** | [`openai/`](openai/) | OpenAI Responses API (`/v1/responses`), SSE streams, curl replays, and parameter notes |
| **Google Gemini** | [`gemini/`](gemini/) | Gemini Interactions API (`/v1beta/interactions`), SSE streams, and API reference spec |
| **Anthropic Claude** | [`claude/`](claude/) | Anthropic Messages API, thinking blocks, tool use, native web search, and cross-protocol streams |
| **DeepSeek** | [`deepseek/`](deepseek/) | Responses API–compatible reasoning payloads (JSON & SSE) |
| **xAI Grok** | [`xai/`](xai/) | Responses API–compatible Grok reasoning payloads (JSON & SSE) |
| **OpenWebUI** | [`openwebui/`](openwebui/) | Client headers, file-tool payloads, mock SSE servers, and parameter guides |
| **LibreChat** | [`librechat/`](librechat/) | MCP tool requests, file input payloads, and file configuration notes |
| **Web Search** | [`web_search/`](web_search/) | Brave Search API request & response schemas |
| **Attachment Matrix** | [`gateway_attachment_test/`](gateway_attachment_test/) | End-to-end OpenWebUI → OpenAI wire-shape captures across 8 file types (`csv`, `docx`, `image`, `json`, `pdf`, `py`, `txt`, `xlsx`) + synthetic fixtures |
| **Core & Benchmarks** | [`schema_core/`](schema_core/), [`bench_test/`](bench_test/) | Go reflection schema prototype and JSON marshal benchmark notes |
| **Architecture Notes** | [`provider_switching_strategy.md`](provider_switching_strategy.md) | Cross-provider conversation context migration design |

---

## Naming Conventions

All directories and files follow lowercase `snake_case` with a consistent slot structure:

```text
<scenario>[_<modifier>]_<kind>.<ext>
```

| Convention | Rule | Examples |
| :--- | :--- | :--- |
| **No redundant prefix** | Omit the parent provider/client name unless representing cross-protocol or cross-source traffic | `claude/kitchen_sink_request.json`, `openai/openwebui_multi_turn_request.json` |
| **Requests** | Native request: `_request.json`; proxy envelope DTO: `gateway_request.json`; partial snippet: `_input.json` / `_input_snippet.json`; replay script: `_curl.sh` | `gemini/gateway_request.json`, `openai/turn2_tool_result_curl.sh` |
| **Responses** | Non-streaming response: `_response.json`; SSE stream: `_stream.sse`; single SSE frame: `_event.sse` | `claude/thinking_tool_call_response.json`, `openai/text_stream.sse` |
| **Shared vocabulary** | `text`, `reasoning`, `thinking`, `tool_call`, `parallel_tool_call`, `parameterless_tool_call`, `turn2_*_tool_result`, `native_web_search`, `image_input`, `pdf_input`, `file_input`, `models_list`, `kitchen_sink`, `error` | Keeps capabilities aligned across providers |

---

## Cross-Provider Payload Matrix

| Capability / Scenario | OpenAI (`openai/`) | Gemini (`gemini/`) | Claude (`claude/`) | DeepSeek / xAI |
| :--- | :--- | :--- | :--- | :--- |
| **Envelope Request DTO** | [`gateway_request.json`](openai/gateway_request.json) | [`gateway_request.json`](gemini/gateway_request.json) | — | — |
| **Text (Non-Stream)** | [`text_response.json`](openai/text_response.json) | [`text_response.json`](gemini/text_response.json) | — | — |
| **Text (SSE Stream)** | [`text_stream.sse`](openai/text_stream.sse) | [`text_stream.sse`](gemini/text_stream.sse) | [`text_stream.sse`](claude/text_stream.sse) | — |
| **Reasoning / Thinking (JSON)** | [`reasoning_text_response.json`](openai/reasoning_text_response.json) | — | [`thinking_tool_call_response.json`](claude/thinking_tool_call_response.json) | [`deepseek/reasoning_response.json`](deepseek/reasoning_response.json), [`xai/grok_reasoning_response.json`](xai/grok_reasoning_response.json) |
| **Reasoning / Thinking (SSE)** | [`reasoning_summary_stream.sse`](openai/reasoning_summary_stream.sse) | [`thought_summary_stream.sse`](gemini/thought_summary_stream.sse) | [`thinking_tool_call_stream.sse`](claude/thinking_tool_call_stream.sse) | [`deepseek/reasoning_stream.sse`](deepseek/reasoning_stream.sse), [`xai/grok_reasoning_stream.sse`](xai/grok_reasoning_stream.sse) |
| **Tool Call (JSON)** | [`tool_call_response.json`](openai/tool_call_response.json), [`reasoning_tool_call_response.json`](openai/reasoning_tool_call_response.json) | [`tool_call_response.json`](gemini/tool_call_response.json) | [`thinking_parallel_tool_call_response.json`](claude/thinking_parallel_tool_call_response.json) | — |
| **Tool Call (SSE)** | [`tool_call_stream.sse`](openai/tool_call_stream.sse) | [`tool_call_stream.sse`](gemini/tool_call_stream.sse) | [`tool_call_stream.sse`](claude/tool_call_stream.sse) | — |
| **Parallel / Zero-Arg Tool (SSE)** | [`parallel_tool_call_stream.sse`](openai/parallel_tool_call_stream.sse), [`parameterless_tool_call_stream.sse`](openai/parameterless_tool_call_stream.sse) | [`parallel_tool_call_stream.sse`](gemini/parallel_tool_call_stream.sse), [`parameterless_tool_call_stream.sse`](gemini/parameterless_tool_call_stream.sse) | — | — |
| **Turn-2 Tool Result Replay** | [`turn2_reasoning_tool_result_input.json`](openai/turn2_reasoning_tool_result_input.json), [`turn2_tool_result_curl.sh`](openai/turn2_tool_result_curl.sh), [`turn2_parallel_tool_result_curl.sh`](openai/turn2_parallel_tool_result_curl.sh) | [`turn2_tool_result_input_snippet.json`](gemini/turn2_tool_result_input_snippet.json) | [`turn2_tool_result_request.json`](claude/turn2_tool_result_request.json), [`turn2_thinking_tool_result_request.json`](claude/turn2_thinking_tool_result_request.json) | — |
| **Native Web Search** | [`native_web_search_response.json`](openai/native_web_search_response.json), [`native_web_search_stream.sse`](openai/native_web_search_stream.sse) | [`web_search_response.json`](gemini/web_search_response.json), [`web_search_stream.sse`](gemini/web_search_stream.sse) | [`native_web_search_response.json`](claude/native_web_search_response.json), [`native_web_search_stream.sse`](claude/native_web_search_stream.sse) | — |
| **Image / File Input** | [`image_input_gateway_request.json`](openai/image_input_gateway_request.json), [`pdf_input_request.json`](openai/pdf_input_request.json), [`file_input_request.json`](openai/file_input_request.json) | [`image_input_request.json`](gemini/image_input_request.json), [`image_input_response.json`](gemini/image_input_response.json), [`image_input_stream.sse`](gemini/image_input_stream.sse) | — | — |
| **Models List** | [`models_list_response.json`](openai/models_list_response.json) | [`models_list_response.json`](gemini/models_list_response.json) | [`models_list_response.json`](claude/models_list_response.json) | — |
| **Streaming Error** | [`error_stream.sse`](openai/error_stream.sse) | [`error_stream.sse`](gemini/error_stream.sse) | — | — |

---

## Attachment Wire-Shape Test Set

[`gateway_attachment_test/`](gateway_attachment_test/) captures how OpenWebUI transmits attachments and how upstream Responses API endpoints handle them across 8 formats (`csv`, `docx`, `image`, `json`, `pdf`, `py`, `txt`, `xlsx`), paired with synthetic probe files under [`gateway_attachment_test/fixtures/`](gateway_attachment_test/fixtures/).

---

## Disclaimer

LLM provider APIs, event schemas, and model behaviors evolve rapidly. All payloads and notes in this repository reflect wire formats observed at the time of capture and are provided for reference only—no guarantee is made regarding timeliness or compatibility with the latest upstream specifications. Always refer to each provider's official documentation for authoritative details.

## Maintenance & Support Policy

This repository is primarily a personal research archive maintained to support my own LLM gateway development. It is made publicly available in the hope that the collected payloads, protocol observations, and experimental findings may benefit other developers.

- Updates follow my personal development needs and schedule.
- No commitment is made to comprehensive API coverage, timely updates, or backward compatibility.
- Issues, corrections, and contributions are welcome, but responses and implementation are not guaranteed.
- This repository does not provide technical support, custom integration services, or on-demand API research.
- Users are responsible for independently validating the archived payloads against their own environments and current API implementations.

**Shared for reference, maintained by personal interest, and provided as-is.**

## License

This project is licensed under the [MIT License](LICENSE).
