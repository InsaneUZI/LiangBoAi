-- 255: 会话级分组切换
-- 记录自动切换前的原始分组 ID，新会话首请求据此路由回原始分组。
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS group_switch_source_group_id BIGINT;
