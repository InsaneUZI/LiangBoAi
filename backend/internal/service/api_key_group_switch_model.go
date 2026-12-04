package service

import (
    "bytes"
    "strings"
)

// ApplyGroupSwitchModelOverride 应用「分组自动切换」写入的模型覆盖值。
//
// 当 API Key 的 group_switch_model 非空时（已完成自动切换并指定了目标模型），
// 把请求体中的 model 强制替换为该模型，保证切换后真正走新模型而不只是换分组。
// 返回改写后的请求体、目标模型名，以及是否实际发生了替换。
// ApplyGroupSwitchModelOverride 应用「分组自动切换」写入的模型覆盖值。
//
// 当 API Key 的 group_switch_model 非空时（已完成自动切换并指定了目标模型），
// 把请求体中的 model 强制替换为该模型，保证切换后真正走新模型而不只是换分组。
// 返回：改写后的请求体、目标模型名、客户端原始模型名(displayModel)、是否实际替换。
// 调用方应在 changed==true 时调用 InstallGroupSwitchDisplayWriter(c, displayModel, target)
// 还原响应展示，displayModel 会由该函数注入 context 供计费链路使用。
func ApplyGroupSwitchModelOverride(apiKey *APIKey, body []byte) ([]byte, string, string, bool) {
    if apiKey == nil {
        return body, "", "", false
    }
    target := strings.TrimSpace(apiKey.GroupSwitchModel)
    if target == "" || len(body) == 0 {
        return body, "", "", false
    }
    // 提取客户端原始请求模型名，供 InstallGroupSwitchDisplayWriter 注入 context 与还原响应展示
    displayModel := strings.TrimSpace(extractModelFromJSONBody(body))
    if displayModel == "" || displayModel == target {
        return body, target, "", false
    }
    newBody := ReplaceModelInBody(body, target)
    if bytes.Equal(newBody, body) {
        return body, target, "", false
    }
    return newBody, target, displayModel, true
}
