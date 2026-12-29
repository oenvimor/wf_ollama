package ollama

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wf_common/trace"
)

func TestGenerateTaskTitle(t *testing.T) {
	ctx, traceID := trace.Ensure(t.Context())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get(trace.Header); got != traceID {
			t.Errorf("下游 trace ID 为 %q，期望 %q", got, traceID)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/generate" {
			t.Errorf("请求为 %s %s", r.Method, r.URL.Path)
		}
		var req struct {
			GenerateRequest
			Stream *bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Model != "test-model" || req.System != taskTitlePrompt || req.Prompt != titlePromptInput("需求正文") ||
			req.Stream == nil || *req.Stream || req.Options["num_predict"] != float64(48) {
			t.Errorf("请求参数不正确：%+v", req)
		}
		_, _ = w.Write([]byte(`{"response":"「任务标题」"}`))
	}))
	defer server.Close()

	ollamaService := newService(server.URL+"/", "test-model", server.Client())
	got, err := ollamaService.GenerateTaskTitle(ctx, "需求正文")
	if err != nil || got != "任务标题" {
		t.Fatalf("GenerateTaskTitle() = %q, %v", got, err)
	}
}

func TestGenerateTaskTitleHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	ollamaService := newService(server.URL, "test-model", server.Client())
	_, err := ollamaService.GenerateTaskTitle(t.Context(), "需求正文")
	if err == nil || err.Error() != "Ollama 返回 HTTP 503" {
		t.Fatalf("GenerateTaskTitle() error = %v", err)
	}
}

func TestGenerateTaskTitleRejectsInvalidOutput(t *testing.T) {
	for _, title := range []string{"", "！！！", "任务标题\n另一行", "这是一个明显超出长度限制的任务标题"} {
		t.Run(title, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"response": title})
			}))
			defer server.Close()

			ollamaService := newService(server.URL, "test-model", server.Client())
			if _, err := ollamaService.GenerateTaskTitle(t.Context(), "需求正文"); err == nil {
				t.Fatalf("标题 %q 应被拒绝", title)
			}
		})
	}
}

func TestNewModelConfiguration(t *testing.T) {
	t.Setenv("WF_OLLAMA_MODEL", "")
	t.Setenv("WF_V2_OLLAMA_MODEL", "")
	if got := New().model; got != "qwen3.5:4b" {
		t.Fatalf("默认模型为 %q", got)
	}
	t.Setenv("WF_V2_OLLAMA_MODEL", "legacy-model")
	if got := New().model; got != "legacy-model" {
		t.Fatalf("兼容配置模型为 %q", got)
	}
	t.Setenv("WF_OLLAMA_MODEL", " local-model ")
	if got := New().model; got != "local-model" {
		t.Fatalf("新配置模型为 %q", got)
	}
}

func TestGenerateWithModelOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(trace.Header) == "" {
			t.Error("无上游 trace ID 时应为下游请求生成 ID")
		}
		var req GenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Model != "override-model" || req.Prompt != "生成一段摘要" || !req.Think {
			t.Errorf("请求参数不正确：%+v", req)
		}
		_, _ = w.Write([]byte(`{"response":"摘要正文"}`))
	}))
	defer server.Close()

	ollamaService := newService(server.URL, "default-model", server.Client())
	got, err := ollamaService.Generate(t.Context(), GenerateRequest{
		Model: "override-model", Prompt: "生成一段摘要", Think: true,
	})
	if err != nil || got != "摘要正文" {
		t.Fatalf("Generate() = %q, %v", got, err)
	}
}

func TestGenerateFullResponse(t *testing.T) {
	var logs strings.Builder
	defer log.SetOutput(log.Writer())
	log.SetOutput(&logs)
	want := strings.Repeat("a", 64<<10) + "末尾"
	body := `{"response":"` + want + `"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	got, err := newService(server.URL, "test-model", server.Client()).Generate(t.Context(), GenerateRequest{Prompt: "长文本"})
	if err != nil || got != want {
		t.Fatalf("返回 %d 字节，期望 %d 字节，错误 %v", len(got), len(want), err)
	}
	if !strings.Contains(logs.String(), body) {
		t.Error("日志缺少完整响应正文")
	}
}
