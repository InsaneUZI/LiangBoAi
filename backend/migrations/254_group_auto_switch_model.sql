-- 分组自动切换：在切换分组的同时可以指定目标模型。
-- groups.auto_switch_target_model 为空表示只切分组、不改模型（保持 241 的行为）。

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS auto_switch_target_model VARCHAR(128) NOT NULL DEFAULT '';

COMMENT ON COLUMN groups.auto_switch_target_model IS
    '自动切换生效后强制使用的模型名；空字符串表示不改变模型';

ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS group_switch_model VARCHAR(128) NOT NULL DEFAULT '';

COMMENT ON COLUMN api_keys.group_switch_model IS
    '自动切换后写入的模型覆盖值；非空时网关强制用它替换请求模型';

