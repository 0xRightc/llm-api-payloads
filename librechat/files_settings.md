# LibreChat Admin Panel：Files & storage

- 页面：http://localhost:3081/configuration?tab=files
- 范围：Base configuration
- 记录日期：2026-12-02
- 页面状态：**0 settings set**。以下是页面展示的默认值、继承值和未设置项，不是可直接导入的 YAML，也不代表其他作用域的设置。空白数值输入不按 0 记录。未修改任何配置。

## 1. Storage（存储）

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| Storage backend | `fileStrategy` | 默认：本地文件系统 |
| All files | `fileStrategies.default` | 继承：本地文件系统 |
| Profile pictures | `fileStrategies.avatar` | 继承：本地文件系统 |
| Images | `fileStrategies.image` | 继承：本地文件系统 |
| Documents | `fileStrategies.document` | 继承：本地文件系统 |
| Skill files | `fileStrategies.skills` | 按文件类型：本地文件系统 |
| CloudFront | — | 未启用；页面注明只能在 `librechat.yaml` 中配置域名和 CloudFront 文件策略，由 LibreChat 启动时加载 |

## 2. File configuration（文件处理）

| 页面选项 | 设置键 | 当前显示 | 含义 |
| --- | --- | --- | --- |
| Server file size limit | `fileConfig.serverFileSizeLimit` | 默认 512 MB | 服务器接受的单文件最大体积 |
| Avatar size limit | `fileConfig.avatarSizeLimit` | 默认 2 MB | 头像上传大小上限 |
| File context size limit | `fileConfig.fileContextSizeLimit` | 默认 128 MB | 文件上下文体积上限 |
| File token limit | `fileConfig.fileTokenLimit` | 默认 100,000 tokens | 单个文件的文本最多可向提示词加入多少 tokens |
| File context character limit | `fileConfig.fileContextCharLimit` | 默认 1,000,000 字符 | 文件上下文字符上限 |
| Legacy file upload UX | `fileConfig.legacyFileUploadUX` | 默认关闭 | 打开后由用户选择文件搜索、代码或文本，而非按文件类型自动路由 |
| Text fallback without tools | `fileConfig.textFallbackWithoutTools` | 默认关闭 | 本轮没有可读该文件的工具时，回退为把提取的文本发给模型 |
| Code environment liveness window | `fileConfig.codeEnvLivenessSafeWindowMs` | 默认 21,600,000 ms（6 小时） | 近期送入代码环境的文件视为仍在，运行前不复查 |

### Upload limits per endpoint

`fileConfig.endpoints` 没有条目。某端点未配置时先使用 `Default` 条目，再回退到 LibreChat 内置默认值。

### Text-extraction MIME types

`fileConfig.text.supportedMimeTypes` 未覆盖，使用页面显示的默认规则（1 条）：

```regex
^[\w.-]+\/[\w.-]+$
```

这条规则匹配常见的 `type/subtype` 格式，但匹配本身不保证该文件能成功提取，也不代表一定走文本路径。

### OCR-eligible MIME types

`fileConfig.ocr.supportedMimeTypes` 未覆盖，使用页面显示的默认规则（8 条）：

```regex
^image\/(jpeg|gif|png|webp|heic|heif)$
^application\/(vnd\.ms-excel|msexcel|x-msexcel|x-ms-excel|x-excel|x-dos_ms_excel|xls|x-xls|vnd\.openxmlformats-officedocument\.spreadsheetml\.sheet)$
^application\/pdf$
^application\/vnd\.openxmlformats-officedocument\.(wordprocessingml\.document|presentationml\.presentation)$
^application\/vnd\.openxmlformats-officedocument\.presentationml\.template$
^application\/vnd\.ms-(word|powerpoint)$
^application\/epub\+zip$
^application\/vnd\.oasis\.opendocument\.(text|spreadsheet|presentation|graphics)$
```

这是 OCR 的 MIME 类型范围，不等于当前已启用 OCR，也不证明某次上传实际走了 OCR。

### Default LLM delivery path

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| Fallback | `fileConfig.defaultLLMDeliveryPath.fallback` | 未设置 |
| Overrides | `fileConfig.defaultLLMDeliveryPath.overrides` | 无规则 |

Fallback 决定未命中 MIME 规则时如何交付：以文件发给提供方、以提取文本发给模型，或不直接发给模型，留给文件搜索等工具处理。Overrides 则按 MIME 模式指定交付方式。页面未显示此实例对 PDF 单独配置的规则。

### Client image resize

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| Enabled | `fileConfig.clientImageResize.enabled` | 默认关闭 |
| Max width | `fileConfig.clientImageResize.maxWidth` | 默认 1,900 px |
| Max height | `fileConfig.clientImageResize.maxHeight` | 默认 1,900 px |
| Quality | `fileConfig.clientImageResize.quality` | 默认 0.92 |

这些选项控制上传前在浏览器做的缩放，不是生成图片保存前的缩放。

### Image generation

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| Percentage | `fileConfig.imageGeneration.percentage` | 未设置；填写后按百分比缩小生成图片，优先于 Pixels |
| Pixels | `fileConfig.imageGeneration.px` | 未设置；限制生成图片保存时的最长边 |

### Skills

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| File size limit | `fileConfig.skills.fileSizeLimit` | 默认 50 MB |
| Import cleanup concurrency | `fileConfig.skills.importCleanupConcurrency` | 默认 8；清理导入失败的技能文件时的并发数 |
| Deletion cleanup concurrency | — | 未设置；此面板只读，通过 `librechat.yaml` 管理 |

### 文件留存与清理

| 页面选项 | 设置键 | 当前显示 |
| --- | --- | --- |
| Retained file cleanup | `fileConfig.retainedFileCleanup` | 未设置（由 LibreChat 决定） |
| Deletion retry limit | `fileConfig.deletionRetryLimit` | 未设置；页面未显示默认值 |
| Vector ownership tracking start | `fileConfig.vectorOwnershipTrackingStart` | 未设置；页面未显示默认值 |
| Vector deletion concurrency | `fileConfig.vectorDeletionConcurrency` | 未设置；页面未显示默认值 |
| Legacy search probe timeout | `fileConfig.legacySearchProbeTimeoutMs` | 未设置；单位 ms，页面未显示默认值 |

### Speech to text

`fileConfig.stt.supportedMimeTypes`：界面没有显式 MIME 条目；不能据此判断运行时没有内置支持类型。

## 3. 输出、文件列表和表格解析

| 页面选项 | 设置键 | 当前显示 | 含义 |
| --- | --- | --- | --- |
| Image output type | `imageOutputType` | 默认 PNG | 生成图片的输出格式 |
| File list limit | `fileListLimit` | 默认 100 | 一次文件列表请求最多返回的文件数；不是存储总量或清理阈值 |
| Spreadsheet parsing → Timeout | `spreadsheetParsing.timeoutMs` | 默认 5,000 ms | 读取单个表格文本的超时 |
| Spreadsheet parsing → Max concurrent | `spreadsheetParsing.maxConcurrent` | 默认 2 | 同时读取的表格数；超过时拒绝，可重试上传 |

## 和你正在排查的问题有关的两点

- **删除会话后文件仍存在**：`Retained file cleanup` 目前是「未设置」，不能把它等同于「关闭」，也不能仅凭这页认定开启它就会随会话级联删除文件。`File list limit` 只管列表返回量，不会清理旧文件。
- **PDF 为什么和其他文件表现不同**：PDF 同时匹配文本提取的通用规则和 OCR 的专用规则；本页没有显式的 PDF 交付覆盖。实际送给 Gateway 的是文件、文本还是工具结果，要看具体请求，不能光凭 MIME 匹配下结论。
