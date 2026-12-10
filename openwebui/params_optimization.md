| OpenWebUI 参数 | OpenAI Gateway | 建议 | 原因 |
|---|---|---|---|
| **Reasoning Effort** | `reasoning.effort` | ⭐ **必须接** | 真正改变模型能力/成本/延迟 |
| **Temperature** | `temperature` | ⚠️ 条件支持 | reasoning ≠ none 时 GPT-6 要移除 |
| **top_p** | `top_p` | ⚠️ 条件支持 | 同上；且官方建议和 temperature 二选一 |
| **max_tokens** | `max_output_tokens` | ⭐ **值得接** | 有明确语义，但需要字段映射 |
| Function Calling | `tools/tool_choice` | ✅ 已有自己的 Tool Runtime | 不建议让这个 UI 开关破坏 Gateway invariant |
| Stream | `stream` | ❌ Gateway 控制 | Conversation 已经定义 stream-only |
| Context compression | Gateway/provider state | ❌ 不直透 | 这是架构行为，不是简单模型采样参数 |
| Seed | —/有限场景 | ❌ 暂时不接 | 对你日常 Chat 没什么核心价值 |
| Stop Sequence | `stop`/协议差异 | ❌ 暂时不接 | reasoning/Responses 主力价值低 |
| logit_bias | — | ❌ 不接 | 老式 token sampling 控制 |
| top_k | — | ❌ 不接 | OpenAI Responses 不属于核心参数 |
| min_p | — | ❌ 不接 | 同上 |
| frequency_penalty | — | ❌ 暂不接 | 对 GPT-6 主力没必要 |
| presence_penalty | — | ❌ 暂不接 | 同上 |
| mirostat* | Ollama | ❌ | 本地模型生态 |
| repeat_* | Ollama | ❌ | 本地模型生态 |
| tfs_z | Ollama | ❌ | 本地模型生态 |
| use_mmap/mlock | Ollama runtime | ❌ | 和 API Gateway 没关系 |
| think (Ollama) | Ollama | ❌ | OpenAI 用 reasoning |
| format (Ollama) | Ollama | ❌ | Structured Output 是另一套语义 |
| num_keep/num_ctx | Ollama | ❌ | 本地 runtime |
