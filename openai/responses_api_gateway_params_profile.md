# OpenAI Responses API 参数学习档案（GPT-5.6 / Gateway）

> 目标：以当前 Gateway 的 `OpenaiPayloadDTO`
> 为基线，记录**已经在用的参数**、**建议继续学习/评估的参数**，以及它们在
> Gateway 架构中的职责边界。
>
> 整理日期：2026-09-20\
> 说明：重点针对 OpenAI **Responses API + GPT-5.6 family**。并非把整个
> Responses 请求 Schema 无差别抄一遍，而是挑与你当前 Text / Stateful /
> Tool Runtime / Context Management 最相关的参数。

------------------------------------------------------------------------

```Responses Request
Responses Request
│
├─ Model / Input
│  ├─ model
│  ├─ instructions
│  └─ input
│
├─ State
│  ├─ store
│  ├─ previous_response_id
│  └─ conversation
│
├─ Context Lifecycle
│  ├─ context_management / compaction
│  └─ truncation
│
├─ Reasoning
│  ├─ context
│  ├─ effort
│  └─ generate_summary
│
├─ Tools
│  ├─ tools
│  ├─ tool_choice
│  └─ parallel_tool_calls
│
├─ Output Contract
│  ├─ text.format
│  ├─ max_output_tokens
│  └─ include
│
├─ Prompt Cache
│  ├─ prompt_cache_options
│  ├─ prompt_cache_breakpoint
│  └─ prompt_cache_key
│
├─ Metadata / Safety
│  ├─ metadata
│  └─ safety_identifier
│
└─ Transport
   └─ stream

```

## 0. 当前 Gateway 请求模型

``` python
class CompactThreshold(BaseModel):
    type: Literal["compaction"] = "compaction"
    compact_threshold: int | None = None


class OpenaiPayloadDTO(BaseModel):
    instructions: str = Field(default="", validate_default=True)
    previous_response_id: str | None = None
    store: Literal[True] = True
    truncation: Literal["auto"] = "auto"
    context_management: list[CompactThreshold]
    stream: bool
    model: str
    tools: list
    input: list

    tool_choice: Literal["auto"] = "auto"
    parallel_tool_calls: Literal[False] = False
```

你当前已经覆盖了 Responses 的核心骨架：

``` text
模型/输入
├─ model
├─ instructions
└─ input

状态
├─ store
└─ previous_response_id

上下文生命周期
├─ context_management
└─ truncation

Tool Runtime
├─ tools
├─ tool_choice
└─ parallel_tool_calls

传输
└─ stream
```

也就是说，当前缺的主要不是"怎么完成一次聊天"，而是**推理状态、输出约束、缓存策略、观测信息和少数控制参数**。

------------------------------------------------------------------------

# 1. 当前已经使用的参数

## `model`

``` python
model: str
```

指定本次 Response 使用的模型。

例如：

``` json
{
  "model": "gpt-5.6-sol"
}
```

### Gateway 中的意义

它不应该只被理解为"传给 OpenAI 的一个字符串"。

Gateway 后续通常还会基于它决定：

-   ModelCaps
-   上下文限制
-   是否支持某些 reasoning 参数
-   是否支持某种 tool
-   图片/文件输入能力
-   provider routing
-   模型切换后的状态兼容性

特别是 GPT-5.6 persisted reasoning：同一 GPT-5.6 family 内的兼容
reasoning 可以复用；跨 family 则不能直接沿用。

------------------------------------------------------------------------

## `instructions`

``` python
instructions: str
```

本次 Response 的高层指令。

你的 Gateway 可以在这里放：

-   Gateway 自己的 system/developer 级行为要求
-   当前时间
-   产品行为约束
-   Tool 使用原则
-   OpenWebUI 之外的统一系统规则

### 与 `input` 的区别

可以简单理解：

``` text
instructions
    ↓
“你应该如何工作”

input
    ↓
“这一轮给你什么内容”
```

### Stateful 场景注意

不要把它误认为 `previous_response_id` 里的普通历史消息。

Gateway 最好明确：

``` text
系统级控制 → instructions
用户/工具/模型上下文 → input / previous_response_id 链
```

------------------------------------------------------------------------

## `input`

``` python
input: list
```

Responses API 当前轮输入。

它可以包含的不只是纯文本，还可能是：

-   message
-   input_text
-   input_image
-   input_file
-   function_call_output
-   以及 Responses item 体系中的其他输入项

### 你当前 Stateful 设计中的关键点

首轮/Bootstrap：

``` text
input = OpenWebUI 提供的完整可用历史
```

已有 `previous_response_id` 后：

``` text
input = 仅当前新增输入
previous_response_id = 上一轮 response id
```

这是正确的 Responses mental model：

``` text
旧上下文 → OpenAI 已保存
新增内容 → input
连接关系 → previous_response_id
```

不要同时：

``` text
previous_response_id
+
再次 replay 已经存在于旧 Response 中的历史
```

否则会产生重复上下文，Function Call 也可能重复。

------------------------------------------------------------------------

## `previous_response_id`

``` python
previous_response_id: str | None
```

把当前请求接到一个已经存在的 Response 后面。

核心意义：

``` text
Response A
   ↓ previous_response_id
Response B
   ↓
Response C
```

它解决的是：

> 当前请求如何访问先前 Response items。

因此它不仅影响"聊天历史"，还会影响 GPT-5.6 的 persisted reasoning：

``` text
previous_response_id
        ↓
允许访问旧 response items
        ↓
reasoning.context = all_turns
        ↓
兼容的旧 reasoning items 才有机会继续进入上下文
```

所以：

``` text
previous_response_id ≠ reasoning.context
```

前者解决"能不能访问旧 Response"。

后者解决"旧 reasoning items 要不要纳入当前推理上下文"。

------------------------------------------------------------------------

## `store`

``` python
store: Literal[True] = True
```

要求 OpenAI 保存 Response，使其可以继续被引用。

你当前架构明显选择了：

``` text
Gateway DB:
chat_id → response_id

OpenAI:
response_id → server-side response state
```

这使得 Gateway 不需要每轮重放完整历史。

### 当前路线

``` text
store=true
+
previous_response_id
```

属于非常典型的 Stateful Responses 集成。

后续如果研究 `store=false`，则会进入另一套 Stateless mental
model，需要自己管理更多 Response items / encrypted reasoning 等内容。

------------------------------------------------------------------------

## `stream`

``` python
stream: bool
```

控制是否使用 SSE 流式响应。

### 对你的 Gateway 来说它不是单纯 UI 参数

因为它直接决定：

``` text
stream=True
    ↓
AsyncGenerator
    ↓
SSE event parsing
    ↓
Observer intercept

stream=False
    ↓
dict
    ↓
一次性 structure adapter
```

你现在 Observer 已经把两条路径汇合到：

``` text
structure_adapter
```

这是非常重要的设计。

------------------------------------------------------------------------

## `tools`

``` python
tools: list
```

告诉模型本轮有哪些工具可以调用。

你的 Gateway 当前会把 OpenWebUI 原始 tools 覆盖为自己的 Tool Registry。

Tools 的定义本身会成为输入上下文的一部分，因此：

-   tools 数量
-   description 长度
-   JSON Schema 大小
-   tools 顺序和稳定性

都会影响：

-   input tokens
-   prompt caching
-   tool selection
-   延迟

所以你之前主动过滤 OpenWebUI 大量无用 tools 是有实际意义的。

------------------------------------------------------------------------

## `tool_choice`

``` python
tool_choice: Literal["auto"] = "auto"
```

控制模型如何选择 Tool。

你当前固定：

``` text
auto
```

意味着：

> 模型自己决定是正常回答，还是调用某个可用 Tool。

这最适合通用 Chat。

后续可以研究其他 Tool Choice 形式，但对你当前 Gateway 而言，`auto`
已经覆盖主流程。

------------------------------------------------------------------------

## `parallel_tool_calls`

``` python
parallel_tool_calls: Literal[False] = False
```

控制模型是否允许一次产生多个并行 Tool Call。

你现在故意固定：

``` python
False
```

这意味着 Gateway Tool Runtime 的状态机被大幅简化：

``` text
Model
 ↓
一个 Tool Call
 ↓
execute
 ↓
function_call_output
 ↓
Model
```

如果未来开启 parallel：

``` text
Model
 ├─ Tool A
 ├─ Tool B
 └─ Tool C
      ↓
并发执行/收集
      ↓
多个 function_call_output
      ↓
继续 Response
```

这会影响：

-   Observer
-   call_id 管理
-   Tool result aggregation
-   超时策略
-   部分失败策略

所以目前固定 `False` 完全可以理解为一个**Gateway Runtime
Policy**，而不是功能缺失。

------------------------------------------------------------------------

# 2. Context Management：你已经开始使用的高级能力

## `context_management`

当前：

``` python
context_management: list[CompactThreshold]
```

例如概念上：

``` json
{
  "context_management": [
    {
      "type": "compaction",
      "compact_threshold": 100000
    }
  ]
}
```

它用于配置服务端 Context Management。

你现在使用的是：

``` text
Compaction
```

也就是当上下文增长到阈值附近时，让 OpenAI 主动压缩上下文状态。

### Compaction 的本质

不是简单：

``` text
删掉最老消息
```

而是：

``` text
旧上下文
   ↓
语义/状态压缩
   ↓
compact item / compacted state
   ↓
继续后续推理
```

它和 `truncation` 是两套机制。

------------------------------------------------------------------------

## `truncation`

当前：

``` python
truncation: Literal["auto"] = "auto"
```

这是**溢出处理策略**。

Mental model：

``` text
Compaction
= 主动管理长期上下文

Truncation
= 真撑不住时如何避免请求直接失败
```

因此你现在：

``` text
context_management = compaction
truncation = auto
```

可以理解为：

``` text
第一层：尽量压缩上下文
第二层：必要时允许自动截断
```

不要把两者合并成同一个概念。

------------------------------------------------------------------------

# 3. 建议加入学习清单：`reasoning`

这是目前最值得你继续研究的一组。

概念模型：

``` python
class ReasoningConfig(BaseModel):
    context: Literal["auto", "current_turn", "all_turns"] | None = None
    effort: str | None = None
    generate_summary: str | None = None
```

具体可用值应继续按目标模型的当前 Schema
校验，不建议现在为了"参数齐全"全部硬编码进 Gateway。

------------------------------------------------------------------------

## `reasoning.context`

GPT-5.6 的关键新维度。

可理解为：

``` text
auto
current_turn
all_turns
```

### `auto`

使用模型自己的默认行为。

GPT-5.6 family 当前默认采用 `all_turns`。

如果你没有业务理由强制改变，`auto`/省略是一个很合理的默认。

### `current_turn`

当前采样只使用当前轮可用的 reasoning，不把旧轮次的 reasoning items
纳入下一次采样上下文。

注意：

``` text
旧聊天内容仍可能存在
≠
旧 reasoning 继续参与
```

### `all_turns`

如果当前请求能够访问先前 Response items，则把**可用且兼容**的旧
reasoning items 纳入当前推理上下文。

例如：

``` text
Response A
GPT-5.6 Sol
产生 reasoning item
       ↓
Response B
previous_response_id = A
reasoning.context = all_turns
       ↓
旧 reasoning 可继续参与
```

### 最重要的 mental model

``` text
Conversation State
        ≠
Reasoning State
```

以及：

``` text
previous_response_id
= 我能访问以前的 Response

reasoning.context
= 我是否把兼容的旧 reasoning 纳入当前采样
```

### 模型切换

GPT-5.6 family 内：

``` text
gpt-5.6-sol
gpt-5.6-terra
gpt-5.6-luna
```

兼容 reasoning 可以跨这些模型复用。

但：

``` text
GPT-5.6 → GPT-5.5
```

属于跨 family，旧 reasoning 不兼容，会被排除。

这意味着 Gateway 将来判断模型切换时，不应该简单地把：

``` text
model changed
```

等价于：

``` text
所有状态全部失效
```

要区分：

``` text
Conversation continuity
Reasoning compatibility
Provider compatibility
```

------------------------------------------------------------------------

## `reasoning.effort`

控制模型投入多少推理计算。

它本质上是在调：

``` text
延迟 / 成本 / 推理深度
```

而不是改变业务逻辑。

Gateway 可以把它理解成：

``` text
Model Runtime Quality Policy
```

例如以后前端可能提供：

``` text
快速
标准
深度
```

然后 Gateway 映射到对应模型支持的 reasoning effort。

### 不建议现在固定死

不同模型支持的 effort 档位可能不同。

更适合放进：

``` text
ModelCaps
```

然后验证。

------------------------------------------------------------------------

## `reasoning.generate_summary`

用于请求 reasoning summary。

非常重要：

``` text
Reasoning Summary
≠
模型原始 Chain of Thought
```

API 不会把隐藏原始推理直接暴露出来。

它返回的是可展示/可消费的 reasoning 摘要。

这对你的 Gateway 很有价值：

``` text
OpenAI reasoning summary
        ↓
Adapter
        ↓
统一 Gateway reasoning event
        ↓
OpenWebUI / 其他前端展示
```

因此以后做"思考过程 UI"时，不应该自己假装拿到了模型完整内部 CoT。

------------------------------------------------------------------------

# 4. 建议学习：Structured Outputs

Responses API 可以通过：

``` text
text.format
```

约束最终文本输出。

概念：

``` json
{
  "text": {
    "format": {
      "type": "json_schema",
      "name": "result",
      "strict": true,
      "schema": {
        "...": "..."
      }
    }
  }
}
```

------------------------------------------------------------------------

## 它和 Function Calling 完全不是一个东西

### Function Calling

目标：

``` text
模型决定：
“我要让外部程序做一件事”
```

例如：

``` text
get_weather(city="Tokyo")
```

然后 Gateway 执行。

### Structured Outputs

目标：

``` text
模型最终回答本身
必须符合某个 JSON Schema
```

例如：

``` json
{
  "risk": "low",
  "reason": "...",
  "confidence": 0.93
}
```

所以：

``` text
Function Calling
= Model → Program

Structured Outputs
= Model → Typed Data
```

这对 Gateway 内部特别适合：

-   classifier
-   router
-   extraction
-   metadata generation
-   Agent-to-Agent contract
-   后台结构化任务

普通 OpenWebUI Chat 不一定需要强制使用。

------------------------------------------------------------------------

# 5. 建议重点学习：Prompt Caching

GPT-5.6 的 Prompt Caching 已经值得单独设计，而不是只看 `cached_tokens`。

相关参数主要包括：

``` text
prompt_cache_options
prompt_cache_breakpoint
prompt_cache_key
```

------------------------------------------------------------------------

## `prompt_cache_options`

GPT-5.6+ 当前可控制：

``` text
mode
ttl
```

### `ttl`

当前 GPT-5.6 支持的值为：

``` text
30m
```

它表达的是缓存的**最短有效时间**。

复用缓存后有效期会刷新。

### `mode`

用于决定缓存断点策略：

``` text
implicit
explicit
```

概念上：

``` text
implicit
= OpenAI 自动选择合适的最新断点

explicit
= 只在你明确标记的位置写缓存
```

------------------------------------------------------------------------

## `prompt_cache_breakpoint`

GPT-5.6 可以在你希望稳定缓存的边界放 breakpoint。

这对你的 Gateway 很有价值，因为你的请求通常有：

``` text
固定 instructions
固定 tools
固定 developer context
------------------------ ← 稳定前缀
变化的用户输入
变化的 tool result
```

理论上最希望缓存的是稳定前缀，而不是把不断变化的后缀也频繁写入缓存。

------------------------------------------------------------------------

## `prompt_cache_key`

这个参数需要特别纠正旧 mental model。

### GPT-5.6 以前

稳定的 `prompt_cache_key` 对缓存路由/命中优化很重要。

### GPT-5.6+

OpenAI 会自动处理缓存路由。

所以：

``` text
prompt_cache_key
```

已经**不是为了让 GPT-5.6 更容易命中缓存而必须设置的东西**。

它更适合：

-   按用户区分缓存核算
-   按 workspace/customer 区分缓存使用
-   减少跨用户缓存命中探测的可能性

例如：

``` text
support:user_123
support:user_456
```

对你的 Gateway 来说，如果以后使用，最好不要直接发送 email 等 PII。

------------------------------------------------------------------------

## Prompt Cache 对你当前 Tool Registry 的意义

你现在会覆盖 OpenWebUI tools：

``` python
raw_json["tools"] = tools_register.openai_tools
```

如果这套 Tools：

-   schema 稳定
-   顺序稳定
-   description 稳定

那么它们更适合作为可缓存稳定前缀的一部分。

反过来，如果每轮都：

``` text
Tool 顺序变化
description 动态变化
schema 动态变化
```

缓存利用会更差。

所以 Prompt Caching 最终会反过来影响你的 Tool Registry 设计。

------------------------------------------------------------------------

# 6. 建议学习：`include`

Responses 默认不会把所有可选细节全部塞给你。

`include` 用来要求 Response 返回某些额外信息。

它的具体支持项应按当前 API Schema / 模型能力选择。

典型意义包括：

``` text
我需要额外的：
- 某些 tool results
- reasoning encrypted content
- logprobs
- 其他默认不返回的 detail
```

### Gateway 为什么应该关心

你现在 Adapter 正在做：

``` text
OpenAI Native Response
       ↓
structured_dto
       ↓
统一 Gateway 数据
```

如果未来某些能力依赖 `include`，那么 Adapter 必须知道：

``` text
“这个字段没返回”
```

究竟是：

``` text
模型没有产生
```

还是：

``` text
请求根本没要求 include
```

两者不能混为一谈。

------------------------------------------------------------------------

# 7. 建议学习：Stateless Responses / Encrypted Reasoning

你当前：

``` python
store = True
previous_response_id = ...
```

属于 Stateful。

但最好把它的镜像路线学明白：

``` text
store = false
```

这时 Gateway 不再依赖 OpenAI 替你长期保存整个 Response 链。

你需要自己维护更多上下文 item。

对于 reasoning，相关能力还包括：

``` text
reasoning.encrypted_content
```

它允许在不暴露原始 reasoning 的情况下，把加密后的 reasoning state
带到后续请求。

### 为什么值得学，但不一定值得改

你的当前架构：

``` text
OpenWebUI chat_id
      ↓
Gateway DB
      ↓
OpenAI response_id
```

非常适合 `store=true`。

所以学习 Stateless 的主要价值是：

> 真正理解 Responses 的状态究竟由谁持有。

而不是为了"参数更多"强行把 Gateway 改成 Stateless。

------------------------------------------------------------------------

# 8. 建议学习：Conversation Object

OpenAI 除了：

``` text
previous_response_id
```

还有更正式的：

``` text
Conversation
```

状态抽象。

两者的思想区别可以先粗略理解为：

``` text
previous_response_id
= Response 链式 continuation

Conversation
= 一个独立持久化的 conversation container
```

你当前已经有：

``` text
OpenWebUI Chat
+
Gateway ChatState
```

所以 OpenAI Conversation 很可能会与你自己的 Conversation
层发生职责重叠。

因此：

``` text
值得学习
≠
一定值得使用
```

你至少应该知道它存在，以及为什么 OpenAI 同时提供：

``` text
Response chain
Conversation object
```

两种状态组织方式。

------------------------------------------------------------------------

# 9. 其他值得知道，但暂时不必急着加入 DTO 的参数

## `max_output_tokens`

限制本次 Response 最大输出 token。

Gateway 可以把它当：

``` text
输出资源上限
```

而不是上下文长度。

注意：

``` text
input/context limit
≠
max_output_tokens
```

适合未来做：

-   用户级配额
-   防止异常长输出
-   某些内部任务固定输出预算

------------------------------------------------------------------------

## `metadata`

给 Response 附加应用侧 metadata。

适合：

-   tracing
-   internal correlation
-   workspace 标识
-   Gateway request tracking

但如果你自己的 DB/日志已经有完善 correlation ID，它未必是必须的。

------------------------------------------------------------------------

## `safety_identifier`

OpenAI 当前提供的稳定终端用户标识，用于帮助检测违反使用政策的应用用户。

如果 Gateway 是多人系统，未来可以研究。

官方建议不要直接发送用户名/email 等识别信息，而是使用稳定的哈希标识。

你目前如果只是自己使用，优先级很低。

------------------------------------------------------------------------

# 10. 建议的 DTO 演化方向

不要为了"OpenAI 有这个字段"就一次性全部塞进去。

更适合按能力拆子模型：

``` python
class OpenAIReasoningConfig(BaseModel):
    context: Literal["auto", "current_turn", "all_turns"] | None = None
    effort: str | None = None
    generate_summary: str | None = None


class OpenAIPromptCacheOptions(BaseModel):
    mode: str | None = None
    ttl: str | None = None


class OpenaiPayloadDTO(BaseModel):
    # Core
    model: str
    input: list
    instructions: str = ""
    stream: bool

    # Stateful
    store: Literal[True] = True
    previous_response_id: str | None = None

    # Context
    truncation: Literal["auto"] = "auto"
    context_management: list[CompactThreshold]

    # Tools
    tools: list
    tool_choice: Literal["auto"] = "auto"
    parallel_tool_calls: Literal[False] = False

    # Advanced - 按需求逐步加入
    reasoning: OpenAIReasoningConfig | None = None
    # text: ...
    # prompt_cache_options: ...
    # prompt_cache_key: ...
    # include: ...
    # max_output_tokens: ...
    # metadata: ...
```

这里最重要的是：

``` text
Optional
≠
应该默认发出去
```

Gateway 最好只在真正需要某项行为时才生成该字段。

------------------------------------------------------------------------

# 11. 参数按职责重新分组

最终可以用这个 mental model 记忆 Responses：

``` text
OpenAI Responses Request
│
├── ① Model / Input
│   ├── model
│   ├── instructions
│   └── input
│
├── ② State
│   ├── store
│   ├── previous_response_id
│   └── conversation（另一种路线）
│
├── ③ Context Lifecycle
│   ├── context_management
│   │      └── compaction
│   └── truncation
│
├── ④ Reasoning
│   └── reasoning
│          ├── context
│          ├── effort
│          └── generate_summary
│
├── ⑤ Tools
│   ├── tools
│   ├── tool_choice
│   └── parallel_tool_calls
│
├── ⑥ Output Contract
│   ├── text.format
│   ├── max_output_tokens
│   └── include
│
├── ⑦ Cache
│   ├── prompt_cache_options
│   ├── prompt_cache_breakpoint
│   └── prompt_cache_key
│
├── ⑧ Application / Safety Metadata
│   ├── metadata
│   └── safety_identifier
│
└── ⑨ Transport
    └── stream
```

------------------------------------------------------------------------

# 12. 以你当前 Gateway 为基准的学习优先级

  能力                                 当前状态         建议
  ------------------------------------ ---------------- -------------------------------------
  `model/input/instructions`           已使用           保持
  `store/previous_response_id`         已使用且是核心   保持
  `stream`                             已使用           保持
  `tools/tool_choice`                  已使用           保持
  `parallel_tool_calls`                主动关闭         暂时合理
  `context_management.compaction`      已使用           继续观察
  `truncation=auto`                    已使用           保持 safety net
  `reasoning.context`                  **建议下一步**   高优先级
  `reasoning.generate_summary`         未接             高优先级，尤其前端展示
  `reasoning.effort`                   未系统化         放进 ModelCaps 思考
  `text.format` / Structured Outputs   未接             高价值，但偏内部任务
  Prompt Caching                       未系统化         高价值，尤其固定 instructions/tools
  `include`                            未系统化         Adapter 完善时研究
  Stateless / encrypted reasoning      未用             先学习，不急着迁移
  Conversation Object                  未用             学 mental model 即可
  `max_output_tokens`                  未明确控制       中优先级
  `metadata`                           未明确使用       按 tracing 需求决定
  `safety_identifier`                  未使用           多用户产品化时再考虑

------------------------------------------------------------------------

# 13. 最关键的几组"不要混淆"

## A. Conversation vs Reasoning

``` text
previous_response_id
= 访问过去 Response

reasoning.context
= 是否利用过去兼容 reasoning
```

------------------------------------------------------------------------

## B. Compaction vs Truncation

``` text
compaction
= 主动压缩长期上下文

truncation
= 超限时的兜底截断
```

------------------------------------------------------------------------

## C. Function Calling vs Structured Outputs

``` text
Function Calling
= 让程序执行动作

Structured Outputs
= 让模型最终输出严格 Typed Data
```

------------------------------------------------------------------------

## D. Stateful vs Stateless

``` text
store=true + previous_response_id
= OpenAI 帮你持有 Response state

store=false + 手动回传 items
= Gateway/调用方自己持有更多 state
```

------------------------------------------------------------------------

## E. Chat Model vs Capability Runtime

``` text
model
= 当前主模型

tools
= 当前主模型可以调用哪些外部能力
```

不要因为某个 capability 最终调用另一个模型，就把它和主 `model`
参数混成一层。

------------------------------------------------------------------------

# 14. 当前最推荐的下一步

不要一次把上述参数全部实现。

建议顺序：

``` text
① reasoning.context
      ↓
理解 Conversation State ≠ Reasoning State

② reasoning.generate_summary
      ↓
完善 reasoning event / 前端展示

③ reasoning.effort
      ↓
进入 ModelCaps

④ Structured Outputs
      ↓
理解 Typed Output 与 Tool Calling 的边界

⑤ Prompt Caching
      ↓
重新审视 instructions/tools 的稳定前缀

⑥ include
      ↓
完善 Adapter 的 Native Response 信息获取

⑦ Stateless + encrypted reasoning
      ↓
完整理解 Responses 状态模型

⑧ Conversation Object
      ↓
与 Gateway 自己的 ChatState 做架构比较
```

到这里，OpenAI Responses 的 **Text / Reasoning / Stateful / Tool /
Context** 主干基本就真正榨透了。

------------------------------------------------------------------------

## 官方资料（核对时使用）

-   OpenAI Reasoning guide\
    https://developers.openai.com/api/docs/guides/reasoning

-   OpenAI Prompt Caching guide\
    https://developers.openai.com/api/docs/guides/prompt-caching

-   OpenAI Structured Outputs guide\
    https://developers.openai.com/api/docs/guides/structured-outputs

-   OpenAI Responses API reference\
    https://developers.openai.com/api/reference/resources/responses
