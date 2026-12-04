package service

import (
	"bytes"
	"context"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const groupSwitchDisplayWriterFlag = "group_switch_display_writer_installed"

// groupSwitchDisplayWriter 仅在响应写回客户端前把 model 字段还原成客户端原始模型名。
// 逐次写入就地替换，不缓冲整段响应，流式时延不变；不触碰请求体、路由、调度、计费与上下文。
type groupSwitchDisplayWriter struct {
	gin.ResponseWriter
	displayModel  string
	upstreamModel string
}

func (w *groupSwitchDisplayWriter) Write(b []byte) (int, error) {
	if patched, changed := rewriteGroupSwitchDisplayPayload(b, w.displayModel, w.upstreamModel); changed {
		if _, err := w.ResponseWriter.Write(patched); err != nil {
			return 0, err
		}
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

func (w *groupSwitchDisplayWriter) WriteString(s string) (int, error) {
	if patched, changed := rewriteGroupSwitchDisplayPayload([]byte(s), w.displayModel, w.upstreamModel); changed {
		if _, err := w.ResponseWriter.Write(patched); err != nil {
			return 0, err
		}
		return len(s), nil
	}
	return w.ResponseWriter.WriteString(s)
}

// InstallGroupSwitchDisplayWriter 在分组自动切换改写请求模型后包装响应写入器，
// 使客户端看到的 model 仍是自己请求的模型。重复调用只生效一次。
func InstallGroupSwitchDisplayWriter(c *gin.Context, displayModel, upstreamModel string) {
	if c == nil || c.Writer == nil {
		return
	}
	displayModel = strings.TrimSpace(displayModel)
	upstreamModel = strings.TrimSpace(upstreamModel)
	if displayModel == "" || upstreamModel == "" || displayModel == upstreamModel {
		return
	}
	if _, exists := c.Get(groupSwitchDisplayWriterFlag); exists {
		return
	}
	// 计费与用量日志回归切换前的分组模型：把客户端原始模型名注入请求上下文，
	// 供计费链路识别本次请求的模型是被分组切换改写过的。
	if c.Request != nil {
		ctx := context.WithValue(c.Request.Context(), ctxkey.GroupSwitchOriginalModel, displayModel)
		c.Request = c.Request.WithContext(ctx)
	}
	c.Set(groupSwitchDisplayWriterFlag, true)
	c.Writer = &groupSwitchDisplayWriter{
		ResponseWriter: c.Writer,
		displayModel:   displayModel,
		upstreamModel:  upstreamModel,
	}
}

// groupSwitchOriginalModel 返回分组自动切换改写请求模型前的客户端原始模型名。
// 返回空字符串表示本次请求未经分组切换改写，计费沿用原有规则。
func groupSwitchOriginalModel(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	model, ok := ctx.Value(ctxkey.GroupSwitchOriginalModel).(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(model)
}

// extractModelFromJSONBody 从 JSON 请求体中提取 "model" 字段值。
// 仅处理简单的顶层 JSON 对象；失败时返回空字符串，调用方走安全降级。
func extractModelFromJSONBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return ""
	}
	if !gjson.ValidBytes(trimmed) {
		return ""
	}
	return gjson.GetBytes(trimmed, "model").String()
}

func rewriteGroupSwitchDisplayPayload(b []byte, displayModel, upstreamModel string) ([]byte, bool) {
	if len(b) == 0 || displayModel == "" || upstreamModel == "" || displayModel == upstreamModel {
		return b, false
	}
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) > 0 && trimmed[0] == '{' && gjson.ValidBytes(trimmed) {
		field := gjson.GetBytes(trimmed, "model")
		if field.Type != gjson.String || field.String() != upstreamModel {
			return b, false
		}
		patched, err := sjson.SetBytes(trimmed, "model", displayModel)
		if err != nil {
			return b, false
		}
		prefixLen := bytes.Index(b, trimmed)
		if prefixLen < 0 {
			return patched, true
		}
		out := make([]byte, 0, len(b)-len(trimmed)+len(patched))
		out = append(out, b[:prefixLen]...)
		out = append(out, patched...)
		out = append(out, b[prefixLen+len(trimmed):]...)
		return out, true
	}
	if !bytes.Contains(b, []byte("data:")) {
		return b, false
	}
	lines := bytes.Split(b, []byte{byte(10)})
	changed := false
	for i, line := range lines {
		data, ok := extractOpenAISSEDataLine(string(line))
		if !ok || !gjson.Valid(data) {
			continue
		}
		updated := data
		for _, path := range []string{"model", "response.model"} {
			if m := gjson.Get(updated, path); m.Type == gjson.String && m.String() == upstreamModel {
				if patched, err := sjson.Set(updated, path, displayModel); err == nil {
					updated = patched
				}
			}
		}
		if updated != data {
			lines[i] = []byte("data: " + updated)
			changed = true
		}
	}
	if !changed {
		return b, false
	}
	return bytes.Join(lines, []byte{byte(10)}), true
}
