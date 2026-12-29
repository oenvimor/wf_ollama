package ollama

import (
	"context"
	_ "embed"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed task_title.txt
var taskTitlePrompt string

// GenerateTaskTitle 根据需求正文生成简短的单行任务标题。
func (c *Service) GenerateTaskTitle(ctx context.Context, requirement string) (string, error) {
	title, err := c.Generate(ctx, GenerateRequest{
		System:  taskTitlePrompt,
		Prompt:  titlePromptInput(requirement),
		Options: map[string]any{"num_predict": 48},
	})
	if err != nil {
		return "", err
	}
	title = strings.TrimSpace(title)
	if strings.ContainsAny(title, "\r\n") {
		return "", errors.New("Ollama 返回了多行任务标题")
	}
	title = strings.TrimFunc(title, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r)
	})
	if title == "" || utf8.RuneCountInString(title) > 14 {
		return "", errors.New("Ollama 返回的任务标题长度无效")
	}
	return title, nil
}

func titlePromptInput(requirement string) string {
	return "请概括以下需求正文。\n<需求正文>\n" + requirement + "\n</需求正文>\n只输出标题。"
}
