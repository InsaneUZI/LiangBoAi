package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
)

// groupSwitchSessionTTL 会话级分组切换标记在 Redis 中的存活时间。
// 标记过期后同 session_id 的新请求会再次走原始分组首请求流程。
const groupSwitchSessionTTL = 24 * time.Hour

// GroupSwitchSessionState 描述一次请求在会话级分组切换下的路由决策结果。
type GroupSwitchSessionState struct {
	// Switched 为 true 表示该请求应走切换后的目标分组（group_switch_model 生效）；
	// 为 false 表示该请求是会话首请求，应路由回原始分组并使用原始模型。
	Switched bool
	// SourceGroupID 是切换前的原始分组 ID，仅在 Switched=false 时有意义。
	SourceGroupID int64
	// TargetModel 是切换后的目标模型（group_switch_model），仅在 Switched=true 时有意义。
	TargetModel string
}

// ResolveGroupSwitchSession 根据分组切换配置与 Redis 会话标记解析当前请求的路由状态。
//
// 决策规则：
//   - 未配置 group_switch_model 或未记录 source_group_id：恒按已切换处理（保持既有行为）。
//   - 请求未携带 session_id：按已切换处理（无法做会话级路由）。
//   - Redis 标记存在：会话首请求已成功，按已切换处理。
//   - Redis 标记缺失：会话首请求尚未成功，按未切换处理（走原始分组/原始模型）。
//   - 缓存读取失败：保守按已切换处理，避免缓存故障时反复打到原始分组。
func ResolveGroupSwitchSession(ctx context.Context, cache GatewayCache, apiKeyID int64, groupSwitchModel string, sourceGroupID int64, sessionID string) GroupSwitchSessionState {
	if groupSwitchModel == "" || sourceGroupID <= 0 {
		return GroupSwitchSessionState{Switched: true, TargetModel: groupSwitchModel}
	}
	if sessionID == "" || apiKeyID <= 0 {
		return GroupSwitchSessionState{Switched: true, TargetModel: groupSwitchModel}
	}
	if cache == nil {
		return GroupSwitchSessionState{Switched: true, TargetModel: groupSwitchModel}
	}
	exists, err := cache.GroupSwitchSessionExists(ctx, apiKeyID, sessionID)
	if err != nil {
		// 缓存读失败：保守按已切换处理。
		return GroupSwitchSessionState{Switched: true, TargetModel: groupSwitchModel}
	}
	if exists {
		return GroupSwitchSessionState{Switched: true, TargetModel: groupSwitchModel}
	}
	return GroupSwitchSessionState{Switched: false, SourceGroupID: sourceGroupID, TargetModel: groupSwitchModel}
}

// MarkGroupSwitchSession 在原始分组首请求成功后写入 Redis 会话标记。
// 同一会话后续请求据此走切换后分组。写入失败仅影响本次标记，不影响请求结果。
func MarkGroupSwitchSession(ctx context.Context, cache GatewayCache, apiKeyID int64, sessionID string) {
	if cache == nil || apiKeyID <= 0 || sessionID == "" {
		return
	}
	_ = cache.SetGroupSwitchSession(ctx, apiKeyID, sessionID, groupSwitchSessionTTL)
}

// WithGroupSwitchSessionRouting 将会话级分组切换路由决策写入 context。
func WithGroupSwitchSessionRouting(ctx context.Context, routing bool) context.Context {
	return context.WithValue(ctx, ctxkey.GroupSwitchSessionRouting, routing)
}

// GroupSwitchSessionRoutingFromContext 读取会话级分组切换路由标记；
// 未设置时返回 false（默认不干预既有路由）。
func GroupSwitchSessionRoutingFromContext(ctx context.Context) bool {
	if v, ok := ctx.Value(ctxkey.GroupSwitchSessionRouting).(bool); ok {
		return v
	}
	return false
}

// ResolveGroupSwitchSessionRouting 在 OpenAI 网关服务上执行会话级分组切换路由解析。
// handler 通过本方法访问服务内部缓存，无需直接依赖 GatewayCache。
func (s *OpenAIGatewayService) ResolveGroupSwitchSessionRouting(ctx context.Context, apiKeyID int64, groupSwitchModel string, sourceGroupID int64, sessionID string) GroupSwitchSessionState {
	var cache GatewayCache
	if s != nil {
		cache = s.cache
	}
	return ResolveGroupSwitchSession(ctx, cache, apiKeyID, groupSwitchModel, sourceGroupID, sessionID)
}

// MarkGroupSwitchSession 在原始分组首请求成功后写入会话标记。
func (s *OpenAIGatewayService) MarkGroupSwitchSession(ctx context.Context, apiKeyID int64, sessionID string) {
	if s == nil {
		return
	}
	MarkGroupSwitchSession(ctx, s.cache, apiKeyID, sessionID)
}
