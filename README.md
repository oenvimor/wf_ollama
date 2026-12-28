# wf_ollama

与 [wf_common](../wf_common/README.md) 同级放置，使用 `wf_common/trace` 传递调用链 ID。

独立 Go 模块，封装 Ollama 模型调用。可直接调用通用文本生成接口，也可使用本模块内置提示词和校验规则的专用方法。

```go
import ollama "wf_ollama"

ollamaService := ollama.New()
title, err := ollamaService.GenerateTaskTitle(ctx, "支持任务创建")
```

`GenerateTaskTitle` 接收需求正文并返回一个简短标题，生成失败时返回错误。调用方可以自行决定如何回退。

## 通用文本生成

```go
text, err := ollama.Generate(ctx, ollama.GenerateRequest{
    System: "用一句话概括下面的需求。",
    Prompt: "支持按任务状态筛选列表",
})
```

包级函数 `ollama.Generate` 在首次调用时初始化并复用默认服务。已经注入 `*ollama.Service` 的调用方可以直接调用实例的 `Generate` 方法。省略 `Model` 时使用默认模型。

调用日志会记录发送的请求 JSON、HTTP 状态码、读完回包的耗时和响应正文。请求和响应日志使用 context 中的同一个 `trace_id`，并记录直接调用方 `caller`。单独调用且没有 trace ID 时会自动生成一个，通过 `X-Trace-ID` 传给 Ollama。请求日志另附 Go 调用栈。响应日志记录完整响应正文。

默认连接本机 `127.0.0.1:11434`，默认模型为 `qwen3.5:4b`。可通过进程环境变量 `WF_OLLAMA_MODEL` 指定另一个已安装的本地模型，旧变量 `WF_V2_OLLAMA_MODEL` 仍可作为回退配置。

与 `wf_server_v2` 并排放置时，V2 通过 Go module 的本地 `replace` 引用本仓库。
