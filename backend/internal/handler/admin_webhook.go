package handler

// 管理后台：Webhook 通知测试。
// 正式配置通过 /api/admin/settings 保存，这里只负责用当前（或表单里尚未保存的）
// 配置发送一条测试消息，方便管理员确认群机器人地址 / 加签密钥是否正确。

import (
	"encoding/json"
	"net/http"
	"strings"

	"mailserver/internal/runtimecfg"
	"mailserver/internal/webhook"
)

// POST /api/admin/webhook/test
// 请求体可选：{"provider":"feishu","url":"https://...","secret":"..."}
// 未提供的字段回退到已保存配置；secret 为空时沿用已保存密钥。
func (a *Admin) WebhookTest(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.mustAdmin(w, r); !ok {
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if a.RT == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "运行时配置未初始化"})
		return
	}
	cfg := webhook.ConfigFrom(a.RT)
	var in struct {
		Provider string `json:"provider"`
		URL      string `json:"url"`
		Secret   string `json:"secret"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in)
	}
	if p := strings.TrimSpace(in.Provider); p != "" {
		if !webhook.ValidProvider(p) {
			writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "不支持的 Webhook 平台"})
			return
		}
		cfg.Provider = webhook.NormalizeProvider(p)
	}
	if u := strings.TrimSpace(in.URL); u != "" {
		cfg.URL = u
	}
	if s := strings.TrimSpace(in.Secret); s != "" {
		cfg.Secret = s
	}
	if cfg.URL == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "未配置 Webhook 地址（webhook_url 为空）"})
		return
	}
	if err := webhook.SendTest(r.Context(), cfg); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "provider": cfg.Provider, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "provider": cfg.Provider})
}

// 确保 runtimecfg.Store 的 Webhook getter 与 webhook.Source 保持一致。
var _ webhook.Source = (*runtimecfg.Store)(nil)
