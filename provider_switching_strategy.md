## 多 Provider 上下文迁移设计

**核心原则：OpenWebUI 是完整对话历史的 Source of Truth；Gateway 不重复维护一套完整历史，只维护 Provider 的状态锚点。**

```text
OpenWebUI Full History
        │
        ├── Provider 连续
        │      ↓
        │   previous_xxx_id
        │   + 最新一轮输入
        │
        └── Provider 切换
               ↓
        全量历史迁移一次
               ↓
        建立目标 Provider 新状态链
```

例如：

```text
OpenAI → OpenAI
previous_response_id + 最新 input

OpenAI → Gemini
OpenWebUI 全量历史
→ 提纯
→ 翻译成 Gemini Step[]
→ 得到 interaction_id

Gemini → Gemini
previous_interaction_id + 最新 input
```

### 跨 Provider 不追求“协议历史 100% 等价”

目标不是：

```text
OpenAI execution history
        ↓
100% 复刻
        ↓
Gemini execution history
```

而是：

```text
原始历史
   ↓
细粒度提纯
   ↓
保留对后续对话真正有价值的信息
   ↓
目标 Provider 原生格式
```

即：

> **连续 Provider 对话追求协议保真；跨 Provider 迁移追求语义保真。**

### 细粒度提纯策略

普通文本是最安全的：

```text
user text       → 原样保留
assistant text  → 原样保留
```

近期仍可能被追问的图片/File：

```text
尽可能保留原始内容
```

较老的图片/File：

```text
原始 image / file → 移除

保留：
用户当时的问题
+
模型对该附件产生的回答
+
必要的占位信息
```

例如：

```text
[用户此前上传过一张图片；
该历史附件未在本次上下文迁移中重新提供]
```

因为很多情况下，**旧附件本身的价值已经被模型响应提取成了文本语义**。

### Function Call 是最不值得强行协议翻译的

不要执着：

```text
OpenAI function_call
        ↓
Gemini function_call
```

因为 `call_id`、生命周期、tool result、Provider metadata 等很难证明语义严格等价。

可以提纯成：

```text
用户原始问题
+
[历史工具执行信息]
调用了什么工具
必要参数
得到了什么结果
+
模型最终回答
```

也就是：

```text
执行协议     → 丢弃/提纯
执行结果事实 → 保留
最终回答     → 保留
```

**不要为了结构保真而伪造目标 Provider 的执行历史。**

### Gemini `Step[]` 的定位

Gemini：

```text
Step[] = Interaction 时间线

user_input
└── Content[]
    ├── text
    └── image

model_output
└── Content[]

function_call
function_result
...
```

所以跨到 Gemini 时最终目标是：

```text
OpenWebUI History
        ↓
Migration Policy
        ↓
提纯后的历史
        ↓
Gemini Adapter
        ↓
Step[]
```

正常连续 Gemini 则完全不需要反复干这个：

```text
第一次 / Provider 切换
→ 全量翻译 Step[]
→ interaction_id

之后
→ previous_interaction_id
→ 只翻译最新输入
```

### 最后一句作为设计原则

我觉得这句最适合直接写进你的设计笔记：

> **Provider 之间不直接互译。OpenWebUI 完整历史是跨 Provider 迁移的共同源；迁移时对历史进行确定性的细粒度提纯，再由目标 Provider Adapter 转换为其原生协议。Gateway 保存 Provider State，而不是重复保存完整 Conversation History。**

再压缩成架构图就是：

```text
                    OpenWebUI
               Full Conversation
                       │
                       ▼
             MigrationContextPolicy
             ├─ Preserve
             ├─ Distill
             └─ Discard
                       │
                       ▼
               Provider Adapter
              ┌────────┴────────┐
              ▼                 ▼
       OpenAI Responses   Gemini Interactions
              │                 │
    previous_response_id   interaction_id
              │                 │
              └──────┬──────────┘
                     ▼
              Gateway State DB
```

这套设计的本质就是：**用一次有控制的、确定性的上下文提纯，换掉跨 Provider 的复杂协议状态转换，同时还能显著减少切模型时的上下文成本。**
