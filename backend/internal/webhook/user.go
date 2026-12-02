package webhook

// 用户级 Webhook 配置读取：供发信队列发送和用户端「测试」使用。
// 密钥用 AES-GCM 加密落库；解密失败（例如 JWT_SECRET 变更）时按空密钥处理。

import (
	"strings"

	"mailserver/internal/model"
	"mailserver/internal/secret"

	"gorm.io/gorm"
)

// UserConfig 读取用户级 Webhook 配置；第二个返回值表示是否已保存过配置。
func UserConfig(db *gorm.DB, uid uint) (Config, bool) {
	if db == nil || uid == 0 {
		return Config{}, false
	}
	var row model.UserWebhook
	if err := db.Where("user_id = ?", uid).First(&row).Error; err != nil {
		return Config{}, false
	}
	var key string
	if row.SecretEnc != "" {
		if b, err := secret.Decrypt(row.SecretEnc); err == nil {
			key = string(b)
		}
	}
	return Config{
		Enabled:  row.Enabled,
		Provider: NormalizeProvider(row.Provider),
		URL:      strings.TrimSpace(row.URL),
		Secret:   key,
	}, true
}
