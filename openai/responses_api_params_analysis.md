## OpenAI Responses API 参数解析

> 整理日期：2026-09-20  
> 作者：Rightc

---

### 请求参数：`instructions`

`instructions` 是 Responses API 提供的**高优先级指令入口**，语义上属于 `system` / `developer` 指令层。

它不是一种新的 `role`，主要用于定义当前请求中模型的行为、规则、目标以及输出方式。其优先级高于普通 `user` 输入，但仍受 OpenAI / Model Spec 等更高层规则约束。

#### Message Role

| Role        | 来源             | 作用                                 |
| ----------- | ---------------- | ------------------------------------ |
| `developer` | 应用开发者       | 应用规则、业务逻辑、高优先级行为约束 |
| `system`    | 应用开发者 / API | 高优先级系统指令                     |
| `user`      | 最终用户         | 用户当前提出的请求与内容             |
| `assistant` | 模型             | 模型此前生成的消息                   |

```text
OpenAI / Model Spec
        │
        ▼
developer / system
        │
        ├── instructions 位于此层
        ▼
      user
        │
        ▼
    assistant
```

> `reasoning`、`function_call`、`function_call_output` 等属于 Responses Item，并不是新的 Role。

#### 与 `previous_response_id`

`instructions` 与 `previous_response_id` **不互斥**。

但 `instructions` **不会通过** `previous_response_id` **自动继承**。如果希望同一套规则持续生效，需要每轮重新传入。

```text
previous_response_id = 延续状态
instructions         = 当前轮高权限规则
```

---

### 请求参数：`previous_response_id`

`previous_response_id` 用于建立多个 Response 之间的**状态连续性**。

每轮 Response 都会产生新的 `response.id`。下一轮将其作为 `previous_response_id` 传入，即可继续使用上一轮已经保存的 Response State。

```text
chat_id
   │
   └── resp_A
          │
          │ previous_response_id = resp_A
          │ input = New User Input
          ▼
        resp_B
          │
          ▼
Gateway 更新：
chat_id → resp_B
```

因此，在 Stateful 模式下，Gateway 不需要每轮重放完整历史，只需要维护：

```text
chat_id → latest response.id
```

Response 默认配置：

```text
store = true
```

OpenAI 默认保存 Response 30 天。

#### `truncation`

默认配置：

```text
truncation = "disabled"
```

超过模型 Context Window 时直接报错。

设置：

```text
truncation = "auto"
```

超出 Context Window 时，会从 Conversation 前部开始丢弃历史 Items，直到能够适配 Context Window。

```text
Old Items      ← 优先丢弃
    ↓
Recent Items
    ↓
Current Input
```

需要注意：

```text
truncation:auto ≠ compaction

truncation → 丢弃旧 Items
compaction → 压缩旧状态
```

因此，`truncation:auto` 更适合作为 Context Overflow 的最后兜底，而不是主要的上下文管理方案。

#### 一句话理解

```text
previous_response_id
        =
“OpenAI 保存状态，
 Gateway 保存最新 resp_id，
 下一轮只发送增量输入。”
```

---

### Stateless Responses

Stateless 没有单独的顶层参数，核心是显式设置：

```json
{
  "store": false
}
```

此时不再依赖 OpenAI 保存 Response State，而是由 Gateway 自己保存，并在下一轮重新提交需要继续使用的 **Input / Output Items**。

```text
Stateful
────────────────────
store = true
previous_response_id = resp_A

OpenAI  ：保存 State
Gateway ：保存 resp_id


Stateless
────────────────────
store = false
previous_response_id = None

Gateway ：保存 State / Items
OpenAI  ：处理本轮提交的 Context
```

#### Stateless 保存的是 Item Stream

Stateless 不能只保存：

```text
user → assistant
```

Responses 的状态由不同类型的 Item 组成，例如：

```text
Conversation State
│
├── message
├── reasoning
├── function_call
├── function_call_output
├── compaction
└── ...
```

因此，Gateway 需要维护的是需要延续的 **Response Item Stream**，而不只是聊天文本。

#### Reasoning State

`store:false` 时，`reasoning` Item 默认可以携带人类不可读的：

```json
{
  "type": "reasoning",
  "encrypted_content": "gAAAAA......"
}
```

`encrypted_content` 是不透明的加密 Reasoning State，并不是可读的 CoT。

Gateway 无需解析：

```text
收到 → 原样保存 → 下一轮原样回传 → 兼容模型继续使用
```

#### Function Call

`function_call` 与 `function_call_output` 同样属于需要维护的状态：

```text
function_call
      │
      │ call_id = call_123
      ▼
function_call_output
      │
      │ call_id = call_123
      ▼
后续 Context
```

因此，不能只保存最终的 Assistant Text。

#### 重要坑点：不要双重注入状态

Stateful：

```text
previous_response_id = resp_C
input = Current Input
```

Stateless：

```text
previous_response_id = None
input = Active Context + Current Input
```

不要这样做：

```text
previous_response_id = resp_C
        +
手动重放 resp_C 已经包含的完整历史
```

否则同一份状态会被重复注入；涉及 `function_call` / `call_id` 时，还可能破坏原有的工具调用关系。

```text
同一份 Conversation State
只能有一个主要 Source of Truth
```

#### Stateless ≠ 无限上下文

Gateway 可以永久保存完整历史，但：

```text
Raw Archive ≠ Active Model Context
```

可以将状态分成：

```text
Gateway Conversation
│
├── Raw Archive
│     └── 完整历史 / UI / 审计 / 回溯
│
└── Active Model Context
      ├── Compacted State
      ├── Recent Turns
      ├── Relevant Memory
      └── Current Input
```

因此，Stateless 的真正价值是：

> **Conversation State 的所有权回到 Gateway。**

#### 一句话理解

```text
Stateful
    = OpenAI 保存状态，Gateway 保存指针

Stateless
    = Gateway 保存状态，OpenAI 负责本轮计算
```

---

### 请求参数：`context_management`

`context_management` 用于配置 Responses API 的**服务端上下文管理策略**。

目前主要用于开启自动 `Compaction`：

```json
{
  "context_management": [
    {
      "type": "compaction",
      "compact_threshold": 200000
    }
  ]
}
```

其中：

```text
type = "compaction"
    → 启用服务端自动压缩

compact_threshold
    → 当上下文 Token 超过该阈值时触发压缩
```

触发后，OpenAI 会将较早的上下文压缩成更小的 **Compaction Item**，保留后续对话所需的关键状态和推理信息，然后继续执行当前 Response。压缩结果属于机器使用的不透明状态，不应由 Gateway 尝试解析或修改。

```text
Conversation Context
───────────────────────────────
Old History
Old Reasoning
Tool State
Recent History
Current Input
        │
        │ > compact_threshold
        ▼
     Compaction
        │
        ▼
[ Compacted State ]
        +
Recent Context
        +
Current Input
```

它同时支持两种状态模式：

```text
previous_response_id
    → OpenAI 自动维护压缩后的 State

Stateless
    → Gateway 保存并继续回传 Compaction Item
```

需要注意：

```text
truncation:auto ≠ compaction

truncation
    → 超窗后直接丢弃旧 Items

compaction
    → 压缩旧状态，尽量保留继续对话所需的信息
```

因此在 Gateway 中：

> **`context_management` 是主动的长上下文管理策略；`truncation:auto` 更适合作为 Context Overflow 的最终兜底。**

---

### Persisted Reasoning

`Persisted Reasoning` 用于控制**历史 Reasoning State 是否继续参与后续轮次的推理**。

通过：

```json
{
  "reasoning": {
    "context": "all_turns"
  }
}
```



控制。

`context` 主要有两种模式：

```text
current_turn
    → 只使用当前轮的 Reasoning

all_turns
    → 历史中兼容的 Reasoning Items
      可以继续参与后续轮次推理
```

可以简单理解为：

```text
Turn 1
User A
   │
   ▼
Reasoning A
   │
   ▼
Answer A
   │
   │ previous_response_id
   ▼
Turn 2
User B
   │
   ├── current_turn
   │      └── 不继续使用 Reasoning A
   │
   └── all_turns
          └── Reasoning A ──► 继续参与本轮推理
```

#### 与 `previous_response_id` 的区别

```text
previous_response_id
    → 延续 Response State
    → “续上下文”

reasoning.context
    → 控制历史 Reasoning State 是否继续参与推理
    → “续思路”
```

因此：

> **`previous_response_id` 负责续上下文，`reasoning.context` 决定是否续思路。**

即使 Conversation State 能够继续，也不代表历史 Reasoning 一定会继续参与当前轮推理。

#### 模型兼容性

Persisted Reasoning 只能在**兼容模型之间复用**。

```text
Conversation State ───────────────► 可以继续

Reasoning State
        │
        ├── 模型兼容 ─────────────► 继续使用
        │
        └── 模型不兼容 ───────────► 不再使用
```

因此切换模型时：

> Conversation 可以继续，但旧 Reasoning State 是否继续参与推理，取决于模型之间是否兼容。

#### 一句话理解

```text
previous_response_id = 续上下文
reasoning.context    = 决定是否续思路
```

> Persisted Reasoning 保存的是模型可继续利用的 Reasoning State，并不是向开发者暴露模型原始 CoT

---

### Reasoning Summary

`Reasoning Summary` 用于返回模型本轮 Reasoning 的**可读摘要**，方便前端展示、日志记录或调试。

通过 `reasoning` 配置请求：

```json
{
  "reasoning": {
    "summary": "auto"
  }
}
```

返回的 `output[]` 中会出现 `reasoning` Item，其 `summary` 中包含可读的推理摘要：

```text
Response
│
└── output[]
     │
     ├── reasoning
     │     └── summary[]
     │           └── summary_text
     │
     └── message
           └── output_text
```

需要注意：

```text
Raw Reasoning / CoT
        │
        ├─────────────────┐
        ▼                 ▼
Persisted Reasoning    Reasoning Summary
模型继续使用            人 / UI 阅读
Opaque State           Readable Summary
```

`Reasoning Summary` **不是模型原始 CoT**。

它只是模型对自身推理过程生成的可读摘要，因此适合：

- 前端展示“思考过程”
- Debug / Observability
- 帮助理解模型的大致推理方向

但不应该将其作为模型回答正确性的证明。

#### 与 Persisted Reasoning 的区别

```text
Persisted Reasoning
    → 给模型使用
    → 影响后续推理连续性

Reasoning Summary
    → 给人 / 程序使用
    → 提供推理过程的可观测性
```

两者互不替代：

> **Persisted Reasoning = 让模型继续思考。**
> **Reasoning Summary = 让人知道模型大概怎么想。**

#### 一句话理解

```text
Reasoning State   = 模型看的
Reasoning Summary = 人看的
```

> `Reasoning Summary` 是对 Reasoning 的可读摘要，而不是原始思维链（CoT）。

---

### Structured Outputs

`Structured Outputs` 用于约束模型的**最终文本输出结构**，使 `output_text` 严格符合指定的 JSON Schema。

Responses API 中通过：

```json
{
  "text": {
    "format": {
      "type": "json_schema",
      "name": "result",
      "strict": true,
      "schema": {
        "type": "object",
        "properties": {
          "name": {
            "type": "string"
          },
          "age": {
            "type": "integer"
          }
        },
        "required": ["name", "age"],
        "additionalProperties": false
      }
    }
  }
}
```

核心结构：

```
text.format
│
├── type = "json_schema"
├── name
├── strict = true
└── schema
      └── JSON Schema
```

设置后：

```
普通输出
    → 自然语言 Text

Structured Outputs
    → 严格符合 JSON Schema 的结构化 Text
```

#### 与 Function Calling 的区别

两者虽然都可以使用 JSON Schema，但解决的是不同问题：

```
Function Calling
    → 约束模型调用 Function 时的 arguments
    → “程序应该执行什么”

Structured Outputs
    → 约束模型最终回答的 output_text
    → “最终数据应该长什么样”
```

因此 `Structured Outputs` **不会改变 Function Call 的协议结构**。

例如 Function Call 返回的：

```
{
  "type": "function_call",
  "arguments": "{\"city\":\"Tokyo\"}"
}
```

其中 `arguments` 仍然是 JSON String，Gateway 仍然需要：

```
json.loads(arguments)
```

#### 与 JSON Mode 的区别

```
json_object
    → 保证输出是合法 JSON
    → 不保证符合指定 Schema

json_schema + strict
    → 保证输出符合指定 JSON Schema
```

因此需要稳定的数据结构时，应优先使用 Structured Outputs，而不是单纯要求模型“返回 JSON”。

#### 注意

`strict` 并不是 `/responses` 的顶层参数，而是在：

```
text.format.strict
```

同时 Structured Outputs 只支持 **JSON Schema 的一个子集**，不能默认认为所有 JSON Schema 关键字都可用。

另外，即使启用了 Structured Outputs，也仍然需要处理：

```
refusal
incomplete response
```

因为模型拒绝回答或输出达到 Token Limit 时，不一定能产生正常的 Schema 数据。

#### 一句话理解

```
Function Calling     = Model → Function
Structured Outputs   = Model → Typed Data
```

> Structured Outputs 约束的是模型最终输出的数据结构，而不是 Function Calling 的传输协议。

---

### Prompt Caching

`Prompt Caching` 用于缓存请求中**重复出现的 Prompt Prefix（提示前缀）**，从而降低后续请求的输入成本和延迟。

GPT-5.6+ 支持两种模式：

```text
implicit = OpenAI 自动选择缓存断点
explicit = Gateway 自己指定缓存断点
```

#### Implicit Cache

默认模式，不配置 `prompt_cache_options` 也会自动启用。

也可以显式写出：

```json
{
  "prompt_cache_options": {
    "mode": "implicit",
    "ttl": "30m"
  }
}
```

OpenAI 自动选择合适的 Cache Breakpoint：

```text
Stable Prefix
──────────────────────
Instructions
Tools
Conversation History
User Input
        │
        ▼
OpenAI 自动选择 Breakpoint
```

适合普通多轮 Conversation：

> **不关心具体缓存在哪里，让 OpenAI 自动处理。**

Implicit 模式下仍然可以在部分 Content Block 上额外添加显式 `prompt_cache_breakpoint`。

------

#### Explicit Cache

如果 Gateway 明确知道哪一段内容长期稳定，可以自己指定缓存边界：

```json
{
  "prompt_cache_options": {
    "mode": "explicit",
    "ttl": "30m"
  },
  "input": [
    {
      "role": "developer",
      "content": [
        {
          "type": "input_text",
          "text": "Stable Gateway Instructions...",
          "prompt_cache_breakpoint": {
            "mode": "explicit"
          }
        }
      ]
    },
    {
      "role": "user",
      "content": "Dynamic User Input..."
    }
  ]
}
```

Breakpoint 表示：

```text
请求开始
│
├── Stable Instructions
├── Stable Context
│
├── ▼ prompt_cache_breakpoint
│
├── Dynamic Context
└── User Input
```

缓存的是：

```text
请求开始 ───────────────► Breakpoint
          整个 Prefix
```

而不是只缓存 Breakpoint 所在的那个 Content Block。

`mode = "explicit"` 后会关闭自动 Implicit Breakpoint，只使用 Gateway 自己指定的断点。

如果：

```text
mode = explicit
+
没有 prompt_cache_breakpoint
```

则该请求不会使用 Prompt Cache。

------

#### 核心原则

Prompt Cache 本质是：

```text
Exact Prefix Match
```

而不是：

```text
“这两段内容语义差不多”
```

因此应该尽量：

```text
Stable Content
    ↓
Instructions
Tools
Schemas
Static Context
    ↓
──────── Breakpoint ────────
    ↓
Dynamic Content
User Input
Current State
```

也就是：

> **稳定内容放前面，动态内容放后面。**

Tools 的定义和顺序也应该尽量保持稳定，否则会降低 Cache Hit。

------

#### GPT-5.6+ Cache 成本

```text
普通 Input     = 1.0x
Cache Write    = 1.25x
Cache Read     = 0.1x
```

因此缓存不是“第一次就省钱”：

```text
第一次
Stable Prefix → Cache Write → 1.25x

后续命中
Stable Prefix → Cache Read  → 0.1x
```

真正的收益来自**同一稳定 Prefix 被反复复用**。

GPT-5.6+ 最短可缓存前缀为：

```text
1024 visible input tokens
```

当前 `ttl` 支持：

```json
{
  "ttl": "30m"
}
```

------

#### `prompt_cache_key`

GPT-5.6+ 不再需要通过 `prompt_cache_key` 优化 Cache Routing，OpenAI 会自动处理。

它现在主要用于不同用户 / Workspace / Customer 之间的缓存用量核算和隔离：

```json
{
  "prompt_cache_key": "user_123"
}
```

单用户 Gateway 通常可以不设置。

------

#### Usage

可以通过 Usage 观察实际缓存效果：

```text
cached_tokens
    → 本轮命中的缓存 Token

cache_write_tokens
    → 本轮写入缓存的 Token
```

因此 Gateway 可以统计：

```text
Cache Write
Cache Hit
Cache Miss
实际节省成本
```

------

#### 注意

```text
Implicit
    → 默认即可使用
    → 可以额外添加 Explicit Breakpoint

Explicit
    → 只使用手动 Breakpoint
    → 没有 Breakpoint = 不使用 Cache
```

每个请求最多执行 **4 次 Cache Write**；Implicit Breakpoint 如果启用，也会占用其中一个名额。

另外：

> 顶层 `instructions` 无法直接添加 `prompt_cache_breakpoint`。

如果希望精确地在 Gateway Instructions 后设置缓存边界，需要将稳定指令放入 `developer` Message 的 `input_text` Content Block 中，再添加 Breakpoint。

------

#### 一句话理解

```text
Implicit
    = OpenAI 帮我决定“缓存到哪里”

Explicit
    = Gateway 自己决定“缓存到哪里”

Breakpoint
    = 从请求开头到这里，作为可复用 Prefix
```

> **Prompt Caching 的精髓不是“缓存 Prompt”，而是让大量请求拥有稳定、完全一致、可重复命中的 Prefix。**

---

### Manual Compaction

除了 `context_management` 的自动 Compaction，Responses API 还提供独立的：

```http
POST /responses/compact
```

用于由 Gateway **主动决定什么时候压缩上下文**。

可以理解为：

```
Automatic Compaction
    → OpenAI 根据 compact_threshold 自动触发

Manual Compaction
    → Gateway 自己决定什么时候触发
```

------

#### 基本使用

Gateway 将当前需要压缩的完整 Context 发送给：

```
POST /responses/compact
```

例如：

```
{
  "model": "gpt-5.6",
  "input": [
    "...Current Context Items..."
  ]
}
```

返回：

```
CompactedResponse
│
├── id
├── output[]
│     └── Compacted Context Items
│
└── usage
```

真正需要继续使用的是：

```
compacted.output
```

下一轮：

```
input = [
    ...compacted.output,
    New User Input
]
```

也就是：

```
Long Context
     │
     ▼
/responses/compact
     │
     ▼
compacted.output
     │
     ├── + New User Input
     ▼
POST /responses
```

------

#### 注意

`/responses/compact` 返回的顶层 `id` **不是新的 Conversation 指针**：

```
CompactedResponse.id
        ≠
previous_response_id
```

不要：

```
previous_response_id = compacted.id
```

真正的压缩结果位于：

```
compacted.output
```

应将这些 Items 作为下一轮 Context 继续提交。

另外，`compacted.output` 应作为一个整体继续使用，不要只挑其中某个 `compaction` Item，也不要尝试解析或修改其中的不透明 Compaction State。

------

#### 与 Automatic Compaction

```
context_management
    │
    └── Automatic
        达到 compact_threshold
        → OpenAI 自动压缩
        → 适合 Stateful Conversation

/responses/compact
    │
    └── Manual
        Gateway 判断时机
        → 主动生成 compacted.output
        → 适合 Gateway 自己管理 Context
```

Manual Compaction 特别适合：

```
Agent Phase A 完成
        │
        ▼
Gateway 主动 Compact
        │
        ▼
生成新的精简 Context
        │
        ▼
进入 Phase B
```

因此它不仅可以根据 Token 数量触发，也可以由 Gateway 根据**业务阶段 / Agent 阶段**主动决定压缩时机。

------

#### 一句话理解

```
Automatic Compaction
    = OpenAI 判断“什么时候压”

Manual Compaction
    = Gateway 判断“什么时候压”
```

> `/responses/compact` 的核心不是获得一段“摘要文本”，而是把当前 Context 转换成一份更小、可以继续交给模型使用的 Context。

---

### Conversation Object

`Conversation Object` 是 OpenAI 提供的**持久化 Conversation State 容器**。

与 `previous_response_id` 的 Response 链不同，它先创建一个长期存在的：

```text
conv_xxx
```

之后所有 Response 都可以挂到这个 Conversation 上。

------

#### 创建 Conversation

```http
POST /conversations
{
  "metadata": {
    "chat_id": "chat_123"
  },
  "items": [
    {
      "type": "message",
      "role": "user",
      "content": "Hello"
    }
  ]
}
```

返回：

```json
{
  "id": "conv_123",
  "object": "conversation",
  "created_at": 1750000000,
  "metadata": {
    "chat_id": "chat_123"
  }
}
```

`items` 可以省略，也可以在创建时直接放入初始 Conversation Items。

因此 Gateway 可以维护：

```text
chat_id → conversation_id
```

------

#### 在 Responses 中使用

之后调用：

```http
POST /responses
```

只需要传入：

```json
{
  "model": "gpt-5.6",
  "conversation": "conv_123",
  "input": [
    {
      "role": "user",
      "content": "继续刚才的问题"
    }
  ]
}
```

Conversation 中已有的 Items 会作为上下文参与当前 Response，而本轮产生的 Input / Output Items 也会加入 Conversation。

因此：

```text
Conversation
│
├── Previous Items
│
├── Current Input
│
└── Current Output
        │
        ▼
下一轮继续使用 conv_123
```

不需要像 `previous_response_id` 一样每轮更新：

```text
resp_A → resp_B → resp_C
```

Conversation ID 可以保持：

```text
conv_123
   │
   ├── Response A
   ├── Response B
   └── Response C
```

------

#### Conversation Items

Conversation 中保存的不只是 Message，也可以包含：

```text
Conversation
│
├── message
├── reasoning
├── function_call
├── function_call_output
└── ...
```

可以通过 Conversations Items API 对这些 Items 进行查询、添加或删除。

例如删除指定 Item：

```http
DELETE /conversations/{conversation_id}/items/{item_id}
conv_123
│
├── item_A
├── item_B  ← DELETE
└── item_C
```

------

#### 更新 Conversation

Conversation 本身可以更新：

```http
POST /conversations/{conversation_id}
```

主要用于修改 `metadata`：

```json
{
  "metadata": {
    "chat_id": "chat_123",
    "status": "archived"
  }
}
```

------

#### 删除 Conversation

```http
DELETE /conversations/{conversation_id}
```

例如：

```text
DELETE /conversations/conv_123
```

返回：

```json
{
  "id": "conv_123",
  "object": "conversation.deleted",
  "deleted": true
}
```

需要注意：

> **删除 Conversation Object 本身不会自动删除其中的 Items。**

如果需要删除具体 Conversation Items，需要通过 Items API 单独处理。

------

#### 与 `previous_response_id` 的区别

```text
previous_response_id
────────────────────────
resp_A
   │
   ▼
resp_B
   │
   ▼
resp_C

Gateway：
chat_id → latest resp_id


Conversation Object
────────────────────────
conv_123
│
├── Item A
├── Item B
├── Item C
└── ...

Gateway：
chat_id → conversation_id
```

另外：

```text
previous_response_id
    → Response 默认保存 30 天

Conversation Object
    → Conversation 与其中 Items
      不受 Response 30 天 TTL 限制
```

`conversation` 与 `previous_response_id` **不能在同一个 Responses 请求中同时使用**。

因此两者本质上是两套 OpenAI 托管状态的方式：

```text
previous_response_id
    = 用 Response 链延续状态

Conversation Object
    = 用持久 Conversation 容器管理状态
```

#### 一句话理解

```text
previous_response_id
    = “从上一份 Response 接着走”

conversation
    = “把所有状态放进同一个长期 Conversation 容器”
```

---

### 请求参数：`include`

`include` 用于指定 Response 中需要**额外返回的数据字段**。

它不会改变模型的推理或行为，只决定：

> **哪些默认省略的附加数据，需要一起返回给 Gateway。**

#### 支持的值

| `include` 值                            | 作用                                                    |
| --------------------------------------- | ------------------------------------------------------- |
| `web_search_call.results`               | 返回 Web Search 的搜索结果                              |
| `web_search_call.action.sources`        | 返回 Web Search 使用的来源信息                          |
| `file_search_call.results`              | 返回 File Search 的检索结果                             |
| `code_interpreter_call.outputs`         | 返回 Code Interpreter 的执行输出                        |
| `computer_call_output.output.image_url` | 返回 Computer Tool 输出中的图片 URL                     |
| `message.input_image.image_url`         | 返回 Message 中输入图片的 URL                           |
| `message.output_text.logprobs`          | 返回模型输出 Token 的 Log Probabilities                 |
| `reasoning.encrypted_content`           | 返回加密后的 Reasoning State，用于 Stateless / ZDR 场景 |

#### Demo

```json
{
  "model": "gpt-5.6",
  "input": "Search the latest OpenAI news",
  "tools": [
    {
      "type": "web_search"
    }
  ],
  "include": [
    "web_search_call.results",
    "web_search_call.action.sources"
  ]
}
```

返回的 `output[]` 中，相应 Item 会携带额外数据：

```text
Response
│
└── output[]
     │
     ├── web_search_call
     │     ├── results        ← include
     │     └── action
     │           └── sources  ← include
     │
     └── message
           └── output_text
```

#### 注意

`include` 本质上是 **Response Projection / Enrichment**：

```text
默认 Response
      │
      │ include
      ▼
Response + Additional Data
```

因此不应该默认把所有字段全部 Include。

```text
需要什么
    ↓
Include 什么
```

否则只会增加 Response Payload 和 Gateway 解析的数据量。

另外：

```text
message.output_text.logprobs
```

返回的是模型生成 Token 的概率信息，**不是回答正确率**。

而：

```text
reasoning.encrypted_content
```

主要用于 Stateless / ZDR 下传递不透明 Reasoning State，并不是可读 CoT。

对于当前 `store:false` 的 Stateless Responses，Reasoning Item 已可以默认携带 `encrypted_content`，因此通常不再需要专门通过 `include` 请求它；该值仍然保留在 `include` 的正式 Schema 中。

#### 一句话理解

```text
include
    =
“模型正常干活，
 但 Response 里额外把这些数据也给我。”
```

> **`include` 控制返回什么附加信息，不控制模型做什么。**

---

## Responses API Request 总结构

下面将前面涉及的主要参数组合成一份完整的 `/v1/responses` Request：

```json
{
  "model": "gpt-5.6",

  "instructions": "You are a helpful assistant.",

  "input": [
    {
      "role": "user",
      "content": [
        {
          "type": "input_text",
          "text": "Hello"
        }
      ]
    }
  ],

  "previous_response_id": "resp_xxx",

  "store": true,

  "stream": true,

  "reasoning": {
    "context": "all_turns",
    "effort": "medium",
    "mode": "standard",
    "summary": "auto"
  },

  "context_management": [
    {
      "type": "compaction",
      "compact_threshold": 200000
    }
  ],

  "truncation": "auto",

  "tools": [
    {
      "type": "function",
      "name": "get_weather",
      "description": "Get weather information for a city.",
      "parameters": {
        "type": "object",
        "properties": {
          "city": {
            "type": "string"
          }
        },
        "required": [
          "city"
        ],
        "additionalProperties": false
      },
      "strict": true
    }
  ],

  "tool_choice": "auto",

  "parallel_tool_calls": false,

  "text": {
    "format": {
      "type": "json_schema",
      "name": "result",
      "strict": true,
      "schema": {
        "type": "object",
        "properties": {
          "answer": {
            "type": "string"
          }
        },
        "required": [
          "answer"
        ],
        "additionalProperties": false
      }
    }
  },

  "prompt_cache_options": {
    "mode": "implicit",
    "ttl": "30m"
  },

  "prompt_cache_key": "user_123",

  "include": [
    "web_search_call.results",
    "web_search_call.action.sources",
    "file_search_call.results",
    "code_interpreter_call.outputs",
    "computer_call_output.output.image_url",
    "message.input_image.image_url",
    "message.output_text.logprobs",
    "reasoning.encrypted_content"
  ],

  "max_output_tokens": 8192
}
```

------

### 总体结构

可以把整个 Request 分成几个区域理解：

```text
Responses Request
│
├── Model
│     └── model
│
├── Instructions
│     └── instructions
│
├── Input
│     └── input[]
│
├── Conversation State
│     ├── previous_response_id
│     ├── conversation
│     └── store
│
├── Reasoning
│     └── reasoning
│           ├── context
│           ├── effort
│           ├── mode
│           └── summary
│
├── Context Management
│     ├── context_management
│     │     └── compaction
│     └── truncation
│
├── Tools
│     ├── tools[]
│     ├── tool_choice
│     └── parallel_tool_calls
│
├── Output Format
│     └── text
│           └── format
│
├── Prompt Cache
│     ├── prompt_cache_options
│     └── prompt_cache_key
│
├── Response Enrichment
│     └── include[]
│
├── Output Limit
│     └── max_output_tokens
│
└── Transport
      └── stream
```

------

### Stateful Request

当前 Gateway 使用 `previous_response_id` 时，实际请求更接近：

```json
{
  "model": "gpt-5.6",

  "instructions": "Gateway Instructions...",

  "input": [
    {
      "role": "user",
      "content": [
        {
          "type": "input_text",
          "text": "Current User Input"
        }
      ]
    }
  ],

  "previous_response_id": "resp_xxx",
  "store": true,

  "stream": true,

  "reasoning": {
    "context": "all_turns",
    "effort": "medium",
    "mode": "standard"
  },

  "context_management": [
    {
      "type": "compaction",
      "compact_threshold": 200000
    }
  ],

  "truncation": "auto",

  "tools": [],
  "tool_choice": "auto",
  "parallel_tool_calls": false
}
```

核心：

```text
previous_response_id
        +
Current Input
        ↓
OpenAI Stored State
        ↓
New Response
```

Gateway 每轮更新：

```text
chat_id → latest response.id
```

------

### Stateless Request

如果由 Gateway 自己管理 Conversation State：

```json
{
  "model": "gpt-5.6",

  "instructions": "Gateway Instructions...",

  "input": [
    "...Previous Input Items...",
    "...Previous Output Items...",
    "...Reasoning Items...",
    "...Tool Items...",
    {
      "role": "user",
      "content": "Current User Input"
    }
  ],

  "store": false,

  "stream": true,

  "reasoning": {
    "context": "all_turns",
    "effort": "medium",
    "mode": "standard"
  },

  "context_management": [
    {
      "type": "compaction",
      "compact_threshold": 200000
    }
  ],

  "truncation": "auto"
}
```

此时：

```text
previous_response_id = 不使用

Gateway
    ↓
Active Context
    ↓
POST /responses
    ↓
New Output Items
    ↓
Gateway 保存
```

------

### Conversation Object Request

如果使用 OpenAI Conversation Object：

```json
{
  "model": "gpt-5.6",

  "conversation": "conv_xxx",

  "instructions": "Gateway Instructions...",

  "input": [
    {
      "role": "user",
      "content": "Current User Input"
    }
  ],

  "store": true,
  "stream": true
}
```

此时不要同时设置：

```json
{
  "conversation": "conv_xxx",
  "previous_response_id": "resp_xxx"
}
```

两者是互斥的 State Mechanism：

```text
previous_response_id
    → Response Chain

conversation
    → Persistent Conversation Container
```

------

### Structured Outputs Request

如果需要最终输出严格符合 Schema：

```json
{
  "model": "gpt-5.6",

  "input": "Return user information.",

  "text": {
    "format": {
      "type": "json_schema",
      "name": "user_info",
      "strict": true,
      "schema": {
        "type": "object",
        "properties": {
          "name": {
            "type": "string"
          },
          "age": {
            "type": "integer"
          }
        },
        "required": [
          "name",
          "age"
        ],
        "additionalProperties": false
      }
    }
  }
}
```

注意：

```text
text.format.strict
    → 约束最终 Output

tools[].strict
    → 约束 Function Arguments
```

它们不是同一个 `strict`。

------

### Explicit Prompt Cache Request

如果 Gateway 自己控制 Cache Boundary：

```json
{
  "model": "gpt-5.6",

  "prompt_cache_options": {
    "mode": "explicit",
    "ttl": "30m"
  },

  "input": [
    {
      "role": "developer",
      "content": [
        {
          "type": "input_text",
          "text": "Stable Gateway Instructions...",
          "prompt_cache_breakpoint": {
            "mode": "explicit"
          }
        }
      ]
    },
    {
      "role": "user",
      "content": [
        {
          "type": "input_text",
          "text": "Dynamic User Input"
        }
      ]
    }
  ]
}
```

这里：

```text
Request Start
      │
      ├── Stable Content
      │
      ├── Stable Content
      │
      ▼
Cache Breakpoint
      │
      ├── Dynamic Content
      └── Current Input
```

缓存的是：

```text
Request Start → Breakpoint
```

整个稳定 Prefix。

------

## 参数关系总图

```text
                         POST /responses
                               │
              ┌────────────────┼────────────────┐
              │                │                │
              ▼                ▼                ▼
           model          instructions         input
                                                  │
                                                  ▼
                                         Current Input Items
                                                  │
        ┌─────────────────────────────────────────┤
        │                                         │
        ▼                                         ▼
 Conversation State                         Reasoning
        │                                         │
        ├── previous_response_id                  ├── context
        ├── conversation                          ├── effort
        └── store                                 ├── mode
                                                  └── summary
        │
        ▼
 Context Management
        │
        ├── context_management
        │      └── compaction
        │
        └── truncation
        │
        ▼
 Tool Runtime
        │
        ├── tools
        ├── tool_choice
        └── parallel_tool_calls
        │
        ▼
 Output Control
        │
        ├── text.format
        ├── max_output_tokens
        └── include
        │
        ▼
 Prompt Cache
        │
        ├── prompt_cache_options
        ├── prompt_cache_key
        └── prompt_cache_breakpoint
        │
        ▼
      Response
```

------

## 最重要的参数关系

```text
instructions
    = 当前轮高权限规则


previous_response_id
    = OpenAI State 的上一轮指针


conversation
    = OpenAI Persistent Conversation Container


store
    = 是否依赖 OpenAI 持久化 Response


reasoning.context
    = 历史 Reasoning 是否继续参与推理


reasoning.effort
    = 推理投入程度


reasoning.mode
    = standard / pro 推理模式


reasoning.summary
    = 是否返回可读 Reasoning Summary


context_management
    = 主动管理长上下文
    = Automatic Compaction


truncation
    = Context Overflow 最终兜底


tools
    = 模型可以调用什么


tool_choice
    = 模型如何选择 Tool


parallel_tool_calls
    = 是否允许并行 Function Calls


text.format
    = 最终输出应该长什么样


prompt_cache_options
    = Cache Policy


prompt_cache_breakpoint
    = Cache Boundary


prompt_cache_key
    = Cache Logical Key


include
    = Response 额外返回什么


max_output_tokens
    = 本轮最大生成 Token
      包括 Visible Output + Reasoning Tokens


stream
    = Response 是否使用 SSE Streaming
```

------

## 最终 Mental Model

整个 `/responses` Request 可以压缩成：

```text
我让谁算？
    → model

我要它遵守什么规则？
    → instructions

这轮给它什么？
    → input

历史状态从哪里来？
    → previous_response_id
       OR conversation
       OR Stateless Replay

以前的思路要不要继续？
    → reasoning.context

这次想多深？
    → reasoning.effort / mode

要不要给我推理摘要？
    → reasoning.summary

上下文太长怎么办？
    → context_management
    → truncation

模型能调用什么？
    → tools

最终答案长什么样？
    → text.format

重复 Prefix 怎么省钱？
    → prompt_cache_*

Response 还要额外给我什么？
    → include

最多生成多少？
    → max_output_tokens

怎么传回来？
    → stream
```

> **Responses Request 本质上就是同时描述：Input、State、Reasoning、Context、Tools、Output、Cache 和 Transport。**