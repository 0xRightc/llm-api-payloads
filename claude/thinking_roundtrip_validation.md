# Claude Messages API — Thinking Round-Trip Validation

## 1. Experiment Metadata

| Property | Value |
| :--- | :--- |
| Test Date | 2026-12-11 (Asia/Shanghai) |
| Provider | Anthropic |
| Endpoint | `POST /v1/messages` |
| API Version | `2026-10-21` |
| Model | `claude-haiku-5-5` |
| Streaming | `false` |
| Thinking Type | `adaptive` |
| Thinking Display | `summarized` |
| Reasoning Effort | `high` |
| Tool Choice | `auto` |
| Parallel Tool Use | Disabled |
| Test Method | Live API requests with controlled payload mutations |
| Total Test Cases | 9 |
| Accepted Requests | 7 |
| Rejected Requests | 2 |

**Reference payload:** [tool_trun2_thinking_request.json](./tool_trun2_thinking_request.json)

The reference payload contains the complete second-turn request used as the baseline for this experiment.

## 2. Background and Objective

When translating Anthropic Messages API payloads into the OpenAI Responses API format, reasoning data introduces structural differences between the two protocols.

OpenAI represents reasoning summaries as an array of structured objects within a Reasoning Item, while Anthropic represents each Thinking Block using a single `thinking` string and an associated `signature`.

Third-party chat clients, protocol translators, and multi-provider gateways may not preserve all reasoning fields during conversation round-trips.

This experiment investigates the actual server-side acceptance boundaries when continuing a tool-use interaction with modified or incomplete assistant content.

The primary objectives are to determine:

- Whether the original Thinking Block must be returned during tool continuation.
- Whether the visible thinking summary must remain unchanged.
- Whether `thinking` and `signature` are independently required.
- Whether assistant text preceding a tool call can be omitted.
- Whether the `caller` field is required for direct tool calls.
- Whether a minimal tool-use and tool-result exchange remains acceptable with adaptive thinking enabled.

## 3. Baseline Payload

The original assistant response contains three sequential content blocks:

```text
assistant.content[]
├── thinking
│   ├── thinking
│   └── signature
├── text
│   └── text
└── tool_use
    ├── id
    ├── name
    ├── input
    └── caller
```

The subsequent user message contains the corresponding `tool_result`.

```text
user.content[]
└── tool_result
    ├── tool_use_id
    └── content
```

The complete, unmodified continuation request is archived in:

[tool_trun2_thinking_request.json](./tool_trun2_thinking_request.json)

## 4. Test Methodology

Each test case starts from the original baseline request.

All unrelated request parameters remain unchanged, including the model, API version, system instructions, tool definition, tool-call identifier, tool arguments, and tool result.

Cases B–H apply individual mutations to the baseline. Case I applies a combined mutation to establish a reduced tool-continuation payload.

HTTP status codes are used to determine whether the upstream API accepts or rejects each request.

## 5. Experimental Results

| ID | Test Scenario | Payload Mutation | HTTP Status | Result |
| :--- | :--- | :--- | :---: | :--- |
| A | Original round-trip | Return all original content blocks unchanged | 200 | PASS |
| B | Empty thinking | Set `thinking` to `""`, preserve the original signature | 200 | PASS |
| C | Modified thinking | Replace `thinking` with `"Hello World"`, preserve the original signature | 200 | PASS |
| D | Missing thinking field | Remove the `thinking` field while retaining the block and signature | 400 | FAIL |
| E | Missing Thinking Block | Remove the entire Thinking Block, preserve text and tool use | 200 | PASS |
| F | Missing Text Block | Remove the assistant Text Block, preserve thinking and tool use | 200 | PASS |
| G | Empty signature | Set `signature` to `""` | 400 | FAIL |
| H | Missing caller | Remove `caller` from the direct Tool Use Block | 200 | PASS |
| I | Minimal tool continuation | Remove Thinking Block, Text Block, and `caller` | 200 | PASS |

**Summary: 7 accepted requests, 2 rejected requests.**

Here, PASS and FAIL describe API request acceptance rather than semantic correctness or reasoning quality.

## 6. Key Findings

### 6.1. Thinking Block Omission Is Tolerated

Completely removing the original Thinking Block did not prevent successful tool continuation in this experiment.

```text
Original: thinking → text → tool_use
Modified:            text → tool_use
Result: HTTP 200
```

The API accepted the continuation request without the original thinking summary or signature.

However, successful request acceptance does not demonstrate that the original reasoning state was preserved.

### 6.2. The Thinking Field Is Required, but Its Value May Be Empty

When a Thinking Block is present, its `thinking` field cannot be omitted.

The following structure was accepted:

```json
{
    "type": "thinking",
    "thinking": "",
    "signature": "<original_signature>"
}
```

Removing the `thinking` field entirely resulted in HTTP 400.

Therefore, an empty string and an absent field are not equivalent at the protocol-validation level.

### 6.3. Visible Thinking Text Can Be Modified

Replacing the original thinking summary with an unrelated test string was accepted when the original signature remained unchanged.

```json
{
    "type": "thinking",
    "thinking": "Hello World",
    "signature": "<original_signature>"
}
```

Result: HTTP 200.

This demonstrates that the tested API implementation did not enforce exact equality between the original visible thinking summary and the submitted summary.

It does not establish whether the modified text is ignored, consumed, or otherwise processed internally.

### 6.4. An Empty Signature Is Rejected

A Thinking Block containing an empty `signature` was rejected with HTTP 400.

Consequently, constructing an incomplete Thinking Block without a usable signature is less compatible than omitting the entire block in the tested scenario.

The behavior of arbitrary, corrupted, or cross-provider signatures was not evaluated in this experiment.

### 6.5. Assistant Text Can Be Omitted

Removing the Text Block preceding the Tool Use Block did not prevent successful continuation.

```text
Original: thinking → text → tool_use
Modified: thinking →        tool_use
Result: HTTP 200
```

This observation concerns request acceptance only. Removing assistant text may alter the conversational context available to the model.

### 6.6. The Caller Field Is Optional for Direct Tool Use

The following field was removed from the original Tool Use Block:

```json
"caller": {
    "type": "direct"
}
```

The resulting continuation request was accepted with HTTP 200.

This observation applies to the tested direct tool-use scenario. Programmatic tool calling and other caller types were not tested.

## 7. Minimal Observed Tool-Continuation Payload

Case I successfully continued the interaction after removing the Thinking Block, Text Block, and `caller` field.

The remaining assistant and user messages were:

```json
[
    {
        "role": "assistant",
        "content": [
            {
                "type": "tool_use",
                "id": "toolu_01BtSmXQmhVxhH3NX14Scsax",
                "name": "get_tokens",
                "input": {
                    "start_time": "2026-12-09 00:00:00",
                    "end_time": "2026-12-09 23:59:59"
                }
            }
        ]
    },
    {
        "role": "user",
        "content": [
            {
                "type": "tool_result",
                "tool_use_id": "toolu_01BtSmXQmhVxhH3NX14Scsax",
                "content": "{\"total_tokens\":123456}"
            }
        ]
    }
]
```

Result: HTTP 200.

This is the minimal successfully tested continuation structure among the evaluated cases, not a formal proof of the smallest possible valid Messages API request.

The remaining request envelope, original user message, tool definitions, and adaptive thinking configuration must still be retained as shown in the reference payload.

## 8. Implications for Cross-Provider Protocol Translation

### 8.1. Structural Mapping

A practical mapping between Anthropic Thinking Blocks and OpenAI Reasoning Items is:

| Anthropic Messages API | OpenAI Responses API |
| :--- | :--- |
| Thinking Block | Reasoning Item |
| `thinking` | `summary[0].text` |
| `signature` | `encrypted_content` |

Each Anthropic Thinking Block is mapped independently to one OpenAI Reasoning Item.

Under this translator-defined invariant, the resulting `summary` array contains either zero or one element.

This is a custom interoperability mapping, not a claim that the native encrypted reasoning formats of the two providers are interchangeable.

### 8.2. Recommended Degradation Strategy

When reconstructing an Anthropic Thinking Block from an OpenAI-compatible Reasoning Item:

| Input Condition | Translation Strategy |
| :--- | :--- |
| `encrypted_content` is absent or empty | Skip the entire Reasoning Item |
| `summary` contains exactly one element | Map its text to `thinking` |
| `summary` contains zero elements | Set `thinking` to `""` |
| `summary` contains multiple elements | Set `thinking` to `""` rather than arbitrarily truncating or concatenating summaries |
| `encrypted_content` is present and known to contain the original Claude signature | Map it to `signature` |

Example Go implementation:

```go
if reasoning.EncryptedContent == "" {
    item.IsSkip = true
    return nil
}

var summaryToThinking string

if len(reasoning.Summary) == 1 {
    summaryToThinking = reasoning.Summary[0].Text
}
```

The serialized Thinking Block must explicitly contain both fields:

```go
type ThinkingBlock struct {
    Thinking  string `json:"thinking"`
    Signature string `json:"signature"`
}
```

Do not apply `omitempty` or `omitzero` to the `thinking` field, because an empty string must remain present in the serialized JSON.

### 8.3. Provider Isolation

A Reasoning Item containing exactly one summary element does not establish that the item originated from Anthropic.

Likewise, a non-empty `encrypted_content` field does not establish that its value is a valid Claude signature.

A protocol translator must distinguish between structural compatibility and native reasoning-state compatibility.

Cross-provider or cross-model reasoning-state migration is outside the validated scope of this experiment.

## 9. Limitations

The results documented here are empirical observations from live API requests using the following configuration:

- API version: `2026-10-21`
- Model: `claude-haiku-5-5`
- Thinking type: `adaptive`
- Thinking display: `summarized`
- Direct function tool calling
- Non-streaming requests

The experiment does not establish that:

- All Anthropic models exhibit identical behavior.
- Other API versions enforce identical validation rules.
- Modified or omitted thinking data preserves reasoning quality.
- Arbitrary or foreign signatures are accepted.
- Thinking signatures are interchangeable between providers.
- Streaming, parallel tool calls, redacted thinking, server-side tools, or programmatic tool calling exhibit identical behavior.
- Future API implementations will preserve these acceptance boundaries.

HTTP 200 indicates successful request acceptance, not lossless reconstruction of the original internal reasoning state.

These findings should be treated as observed implementation behavior rather than a replacement for the official Anthropic API contract.

Whenever possible, original Thinking Blocks should be preserved and returned unchanged. The degradation strategies described above are intended for interoperability scenarios in which the original data is unavailable or structurally incompatible.

## 10. Conclusion

The tested Claude Messages API implementation distinguishes between missing optional content blocks and malformed content blocks that are explicitly submitted.

The main findings are:

- The entire Thinking Block may be omitted in the tested tool-continuation scenario.
- When a Thinking Block is submitted, the `thinking` field must be present.
- The visible thinking summary may be empty or modified while retaining the original signature.
- An empty signature is rejected.
- Assistant Text Blocks and direct-tool `caller` fields may be omitted.
- A reduced tool-use and tool-result exchange was accepted with adaptive thinking enabled.

For multi-provider gateways and protocol translators, these observations support a conservative degradation strategy:

**Preserve original reasoning data whenever possible, omit unavailable reasoning state when necessary, and avoid constructing malformed native content blocks.**

---

**Reference:** [Original tool-continuation request](./tool_trun2_thinking_request.json)

**Repository:** [0xRightc/llm-api-payloads](https://github.com/0xRightc/llm-api-payloads)
