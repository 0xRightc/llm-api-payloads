| OpenWebUI 参数                | 是什么                                 | 对你有没有用                               |
| ----------------------------- | -------------------------------------- | ------------------------------------------ |
| **流式对话响应 `stream`**     | 是否要求流式返回                       | ⭐⭐⭐⭐⭐ 必须                                 |
| **Stream Delta Chunk Size**   | OpenWebUI 对流式 delta 的分块/聚合行为 | ⭐ 前端行为，通常别传 Provider              |
| **上下文压缩阈值**            | OpenWebUI/上下文管理相关               | ⭐⭐ Gateway 是否使用取决于你的上下文策略    |
| **函数调用 Function Calling** | 是否启用工具调用                       | ⭐⭐⭐⭐⭐ 必须关注                             |
| **推理过程标签**              | 用什么标签识别 reasoning/thinking      | ⭐ 前端解析配置，不是标准模型采样参数       |
| **Seed**                      | 随机种子，尽量提高相同输入的可复现性   | ⭐⭐ 可选                                    |
| **Stop Sequence**             | 模型生成到指定字符串停止               | ⭐⭐⭐ 有用                                   |
| **Temperature**               | token 采样随机程度(温度)               | ⭐⭐⭐⭐ 有用                                  |
| **Reasoning Effort**          | 推理模型的思考强度                     | ⭐⭐⭐⭐⭐ 很有用，但 Provider-specific mapping |
| **logit_bias**                | 对指定 token 的 logits 加减权重        | ⭐ 基本不用                                 |
| **max_tokens**                | 最大输出 token 数                      | ⭐⭐⭐⭐⭐ 有用，但需要改名映射                 |
| **top_k**                     | 只从概率最高的 K 个 token 里采样       | ⭐⭐ Gemini 支持，OpenAI Responses 不通用    |
| **top_p**                     | nucleus sampling，限定累计概率范围     | ⭐⭐⭐⭐ 有用                                  |
| **min_p**                     | 丢弃概率过低的 token                   | ⭐ Ollama/部分推理后端系                    |
| **frequency_penalty**         | token 出现越多，惩罚越重               | ⭐⭐ 部分 Provider 支持                      |
| **presence_penalty**          | 出现过就惩罚，不管出现几次             | ⭐⭐ 部分 Provider 支持                      |
| **mirostat**                  | Mirostat 自适应采样                    | ❌ 主要 Ollama/llama.cpp 生态               |
| **mirostat_eta**              | Mirostat 学习率                        | ❌                                          |
| **mirostat_tau**              | Mirostat 目标 surprise/perplexity      | ❌                                          |
| **repeat_last_n**             | 在最近 N token 范围内做重复惩罚        | ❌ Ollama 类                                |
| **tfs_z**                     | Tail Free Sampling                     | ❌ Ollama/本地模型系                        |
| **repeat_penalty**            | 重复 token 惩罚倍率                    | ❌/⭐ 主要本地模型                           |
| **use_mmap**                  | mmap 加载本地模型                      | ❌ 跟商业 API 完全没关系                    |
| **use_mlock**                 | 把模型内存锁在 RAM                     | ❌                                          |
| **think (Ollama)**            | Ollama thinking 开关                   | ❌ 对你的商业 Provider 没意义               |
| **format (Ollama)**           | Ollama 输出格式/JSON 等                | ❌ 不能直接跨 Provider                      |
| **num_keep (Ollama)**         | 保留上下文前 N token                   | ❌                                          |

