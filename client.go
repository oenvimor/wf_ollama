package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"wf_ollama/trace"
)

type Service struct {
	baseURL string
	model   string
	http    *http.Client
}

// New 创建使用本地 Ollama 的服务，并读取默认模型配置。
func New() *Service {
	model := strings.TrimSpace(os.Getenv("WF_OLLAMA_MODEL"))
	if model == "" {
		// 兼容拆分前的本地配置。
		model = strings.TrimSpace(os.Getenv("WF_V2_OLLAMA_MODEL"))
	}
	if model == "" {
		model = "qwen3.5:4b"
	}
	return newService("http://127.0.0.1:11434", model, &http.Client{Timeout: 10 * time.Second})
}

func newService(baseURL, model string, httpClient *http.Client) *Service {
	return &Service{baseURL: strings.TrimRight(baseURL, "/"), model: model, http: httpClient}
}

// GenerateRequest 是非流式生成的输入。Model 为空时使用服务的默认模型。
type GenerateRequest struct {
	Model   string         `json:"model"`
	System  string         `json:"system,omitempty"`
	Prompt  string         `json:"prompt"`
	Think   bool           `json:"think"`
	Options map[string]any `json:"options,omitempty"`
}

var defaultService = sync.OnceValue(New)

// Generate 使用首次调用时初始化的默认服务生成文本。
func Generate(ctx context.Context, req GenerateRequest) (string, error) {
	return defaultService().generate(ctx, req)
}

// Generate 向 Ollama 发起非流式生成并返回回复正文。
func (c *Service) Generate(ctx context.Context, req GenerateRequest) (string, error) {
	return c.generate(ctx, req)
}

func (c *Service) generate(ctx context.Context, req GenerateRequest) (string, error) {
	ctx, traceID := trace.Ensure(ctx)
	if req.Model = strings.TrimSpace(req.Model); req.Model == "" {
		req.Model = c.model
	}
	payload, err := json.Marshal(struct {
		GenerateRequest
		Stream bool `json:"stream"`
	}{GenerateRequest: req, Stream: false})
	if err != nil {
		return "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/generate", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(trace.Header, traceID)
	caller, stack := generateCallStack()
	log.Printf("Ollama request: trace_id=%s caller=%s method=%s url=%s body=%s\nstack:\n%s",
		traceID, caller, request.Method, request.URL, payload, stack)

	startedAt := time.Now()
	rsp, err := c.http.Do(request)
	if err != nil {
		log.Printf("Ollama response: trace_id=%s caller=%s url=%s duration=%s error=%v", traceID, caller, request.URL, time.Since(startedAt), err)
		return "", err
	}
	defer rsp.Body.Close()

	body, readErr := io.ReadAll(rsp.Body)
	log.Printf("Ollama response: trace_id=%s caller=%s url=%s status=%d duration=%s read_error=%v body=%s",
		traceID, caller, request.URL, rsp.StatusCode, time.Since(startedAt), readErr, body)

	if rsp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama 返回 HTTP %d", rsp.StatusCode)
	}
	if readErr != nil {
		return "", fmt.Errorf("读取 Ollama 回复失败：%w", readErr)
	}

	var result struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析 Ollama 回复失败：%w", err)
	}
	return result.Response, nil
}

func generateCallStack() (caller, stack string) {
	var pcs [32]uintptr
	// 跳过 runtime.Callers、本函数、generate 和公开的 Generate 入口。
	n := runtime.Callers(4, pcs[:])
	if n == 0 {
		return "unknown", ""
	}

	frames := runtime.CallersFrames(pcs[:n])
	var lines strings.Builder
	for {
		frame, more := frames.Next()
		if caller == "" {
			caller = frame.Function
		}
		fmt.Fprintf(&lines, "  %s (%s:%d)\n", frame.Function, frame.File, frame.Line)
		if !more {
			break
		}
	}
	return caller, strings.TrimSuffix(lines.String(), "\n")
}
