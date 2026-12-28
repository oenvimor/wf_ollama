// Package trace 在 context 和 HTTP 请求之间传递调用链 ID。
package trace

import (
	"context"
	"crypto/rand"
)

const Header = "X-Trace-ID"

type idKey struct{}

// ID 返回 context 中已有的 trace ID。
func ID(ctx context.Context) string {
	id, _ := ctx.Value(idKey{}).(string)
	return id
}

// Ensure 复用已有 ID，或创建一个带新 ID 的子 context。
func Ensure(ctx context.Context) (context.Context, string) {
	if id := ID(ctx); id != "" {
		return ctx, id
	}
	id := rand.Text()
	return context.WithValue(ctx, idKey{}, id), id
}
