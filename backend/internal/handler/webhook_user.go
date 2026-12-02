package handler

// 用户级 Webhook 通知设置：每个用户可配置自己的飞书/钉钉/企业微信/自定义地址。
// 系统级 Webhook 由管理员在 /api/admin/settings 配置，两级可同时生效。

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"mailserver/internal/model"
	"mailserver/internal/secret"
	"mailserver/internal/webhook"

	"gorm.io/gorm"
)

// WebhookBox 用户级 Webhook 配置。
type WebhookBox struct{ DB *gorm.DB }

type userWebhookView struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"`
	URL       string `json:"url"`
	SecretSet bool   `json:"secret_set"`
}

type userWebhookInput struct {
	Enabled     *bool  `json:"enabled"`
	Provider    string `json:"provider"`
	URL         string `json:"url"`
	Secret      string `json:"secret"`
	ClearSecret bool   `json:"clear_secret"`
}

func viewUserWebhook(row model.UserWebhook) userWebhookView {
	return userWebhookView{
		Enabled:   row.Enabled,
		Provider:  webhook.NormalizeProvider(row.Provider),
		URL:       strings.TrimSpace(row.URL),
		SecretSet: row.SecretEnc != "",
	}
}

func loadUserWebhook(db *gorm.DB, uid uint) (model.UserWebhook, bool, error) {
	var row model.UserWebhook
	if err := db.Where("user_id = ?", uid).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.UserWebhook{UserID: uid}, false, nil
		}
		return model.UserWebhook{}, false, err
	}
	return row, true, nil
}

// applyUserWebhookInput 校验并写入配置；空 secret 表示保留原密钥。
func applyUserWebhookInput(row *model.UserWebhook, in userWebhookInput) error {
	p := strings.TrimSpace(in.Provider)
	if p == "" {
		p = webhook.ProviderCustom
	}
	if !webhook.ValidProvider(p) {
		return errors.New("不支持的 Webhook 平台")
	}
	row.Provider = webhook.NormalizeProvider(p)
	row.URL = strings.TrimSpace(in.URL)
	if row.URL != "" {
		if err := webhook.ValidateURL(row.URL); err != nil {
			return err
		}
	}
	if in.Enabled != nil {
		row.Enabled = *in.Enabled
	}
	if row.Enabled && row.URL == "" {
		return errors.New("启用 Webhook 前请填写 Webhook 地址")
	}
	if in.ClearSecret {
		row.SecretEnc = ""
	}
	if s := strings.TrimSpace(in.Secret); s != "" {
		enc, err := secret.Encrypt([]byte(s))
		if err != nil {
			return errors.New("签名密钥加密失败")
		}
		row.SecretEnc = enc
	}
	return nil
}

// GET /api/webhook   PUT /api/webhook
func (h *WebhookBox) Settings(w http.ResponseWriter, r *http.Request) {
	uid, ok := uidOf(h.DB, w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		row, _, err := loadUserWebhook(h.DB, uid)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "读取配置失败"})
			return
		}
		writeJSON(w, 200, viewUserWebhook(row))

	case http.MethodPut:
		row, exists, err := loadUserWebhook(h.DB, uid)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "读取配置失败"})
			return
		}
		var in userWebhookInput
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "bad body"})
			return
		}
		if err := applyUserWebhookInput(&row, in); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if !exists {
			row.UserID = uid
			if err := h.DB.Create(&row).Error; err != nil {
				writeJSON(w, 500, map[string]string{"error": "保存失败"})
				return
			}
		} else if err := h.DB.Save(&row).Error; err != nil {
			writeJSON(w, 500, map[string]string{"error": "保存失败"})
			return
		}
		writeJSON(w, 200, viewUserWebhook(row))

	default:
		w.WriteHeader(405)
	}
}

// POST /api/webhook/test
// 请求体可选：{provider,url,secret}；未提供的字段回退到已保存配置。
func (h *WebhookBox) Test(w http.ResponseWriter, r *http.Request) {
	uid, ok := uidOf(h.DB, w, r)
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	row, _, err := loadUserWebhook(h.DB, uid)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "读取配置失败"})
		return
	}
	cfg := webhook.Config{
		Enabled:  true,
		Provider: webhook.NormalizeProvider(row.Provider),
		URL:      strings.TrimSpace(row.URL),
	}
	if row.SecretEnc != "" {
		if b, err := secret.Decrypt(row.SecretEnc); err == nil {
			cfg.Secret = string(b)
		}
	}

	var in userWebhookInput
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in)
	}
	if p := strings.TrimSpace(in.Provider); p != "" {
		if !webhook.ValidProvider(p) {
			writeJSON(w, 400, map[string]string{"error": "不支持的 Webhook 平台"})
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
		writeJSON(w, 200, map[string]any{"ok": false, "error": "未配置 Webhook 地址"})
		return
	}
	if err := webhook.SendTest(r.Context(), cfg); err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "provider": cfg.Provider, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "provider": cfg.Provider})
}
