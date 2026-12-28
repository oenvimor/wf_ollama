package ollama

// GenerateRequest 是非流式生成的输入。Model 为空时使用服务的默认模型。
type GenerateRequest struct {
	Model   string         `json:"model"`
	System  string         `json:"system,omitempty"`
	Prompt  string         `json:"prompt"`
	Think   bool           `json:"think"`
	Options map[string]any `json:"options,omitempty"`
}

type generateHTTPRequest struct {
	GenerateRequest
	Stream bool `json:"stream"`
}
