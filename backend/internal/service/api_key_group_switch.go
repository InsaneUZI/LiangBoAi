package service

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// groupAutoSwitchRecorder 是"请求成功计费后累计自动切换计数"的可选能力。
//
// 由 *APIKeyService 实现，调用方通过 APIKeyQuotaUpdater 做类型断言获取，
// 这样无需给 APIKeyQuotaUpdater 的所有实现（含测试桩）新增方法。
type groupAutoSwitchRecorder interface {
	RecordGroupAutoSwitch(ctx context.Context, apiKey *APIKey)
}

// apiKeyGroupSwitcher 是 APIKeyRepository 的可选扩展能力：
// 原子累计成功请求数、达到阈值后原子地把 Key 切到目标分组。
// 单独抽成小接口，避免污染 APIKeyRepository 及其全部测试桩。
type apiKeyGroupSwitcher interface {
	IncrementGroupSwitchCount(ctx context.Context, apiKeyID, groupID int64) (int, error)
	SwitchAPIKeyGroup(ctx context.Context, apiKeyID, fromGroupID, toGroupID int64, minimumCount int, targetModel string) (bool, error)
}

// recordGroupAutoSwitchBestEffort 在成功计费路径上触发分组自动切换。
// 任何失败都只记日志：请求已经成功并完成计费，统计/切组的失败不应回传给用户。
func recordGroupAutoSwitchBestEffort(ctx context.Context, updater APIKeyQuotaUpdater, apiKey *APIKey) {
	if updater == nil || apiKey == nil {
		return
	}
	recorder, ok := updater.(groupAutoSwitchRecorder)
	if !ok {
		return
	}
	recorder.RecordGroupAutoSwitch(ctx, apiKey)
}

// RecordGroupAutoSwitch 累计一次"成功请求"，并在达到分组阈值时把该 API Key 切到目标分组。
//
// 语义（与产品约定一致）：
//   - 计数按 API Key 维度，只统计成功请求；
//   - 切走后保持目标分组，不再自动切回；
//   - 目标分组在切换时自动补授权，保证普通用户切组后不会被 GROUP_NOT_ALLOWED 拦截。
func (s *APIKeyService) RecordGroupAutoSwitch(ctx context.Context, apiKey *APIKey) {
	if s == nil || apiKey == nil || apiKey.ID <= 0 || apiKey.Group == nil {
		return
	}
	targetGroupID, targetModel, afterRequests, ok := apiKey.Group.AutoSwitchRule()
	if !ok {
		return
	}
	repo, ok := s.apiKeyRepo.(apiKeyGroupSwitcher)
	if !ok {
		return
	}

	// 计费与用量记录运行在后台任务里，原始 ctx 可能已随请求结束被取消；
	// 换一个脱离取消链但带超时的上下文，避免统计写库被连带取消。
	if ctx == nil {
		ctx = context.Background()
	}
	workCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	count, err := repo.IncrementGroupSwitchCount(workCtx, apiKey.ID, apiKey.Group.ID)
	if err != nil {
		logger.LegacyPrintf("service.api_key", "increment group switch count failed: key=%d group=%d err=%v", apiKey.ID, apiKey.Group.ID, err)
		return
	}
	if count < afterRequests {
		return
	}

	switched, err := repo.SwitchAPIKeyGroup(workCtx, apiKey.ID, apiKey.Group.ID, targetGroupID, afterRequests, targetModel)
	if err != nil {
		logger.LegacyPrintf("service.api_key", "auto switch group failed: key=%d from=%d to=%d err=%v", apiKey.ID, apiKey.Group.ID, targetGroupID, err)
		return
	}
	if !switched {
		// 并发下别的请求已经完成切换，或分组已被手动改走。
		return
	}

	// 目标分组可能是专属分组，或用户开启了公开分组限制：
	// 管理员在分组上配置了这条规则即视为统一授权，这里补齐用户分组授权，
	// 否则下一次请求会在鉴权阶段被 GROUP_NOT_ALLOWED 拒绝。
	if s.userRepo != nil && apiKey.UserID > 0 {
		if err := s.userRepo.AddGroupToAllowedGroups(workCtx, apiKey.UserID, targetGroupID); err != nil {
			logger.LegacyPrintf("service.api_key", "grant auto switch target group failed: user=%d group=%d err=%v", apiKey.UserID, targetGroupID, err)
		}
	}

	s.InvalidateAuthCacheByKey(workCtx, apiKey.Key)
	logger.LegacyPrintf("service.api_key", "group auto switched: key=%d user=%d from=%d to=%d after_requests=%d target_model=%s", apiKey.ID, apiKey.UserID, apiKey.Group.ID, targetGroupID, afterRequests, targetModel)
}
