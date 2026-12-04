-- 分组自动切换：管理员在分组上配置「本分组成功请求达到 N 次后，把 API Key 切到目标分组」。
-- 计数按 API Key 维度，仅统计成功请求；切走后保持不变（直到再次手动调整分组）。

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS auto_switch_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS auto_switch_after_requests INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS auto_switch_target_group_id BIGINT;

COMMENT ON COLUMN groups.auto_switch_enabled IS
    '是否启用分组自动切换：API Key 在本分组成功请求达到阈值后切到目标分组';
COMMENT ON COLUMN groups.auto_switch_after_requests IS
    '自动切换阈值（累计成功请求数），<=0 表示不切换';
COMMENT ON COLUMN groups.auto_switch_target_group_id IS
    '自动切换的目标分组 ID';

ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS group_switch_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS group_switch_count_group_id BIGINT;

COMMENT ON COLUMN api_keys.group_switch_count IS
    '当前分组上累计的成功请求数（用于分组自动切换）';
COMMENT ON COLUMN api_keys.group_switch_count_group_id IS
    '自动切换计数所属的分组 ID；分组变化后计数从 1 重新开始';
