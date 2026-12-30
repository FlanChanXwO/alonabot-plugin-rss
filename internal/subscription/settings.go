package subscription

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/config"
)

// Settings 保存当前调用的配置快照。
type Settings struct {
	RefreshMinutes   int
	MaxMediaMB       int
	Preview          bool
	DefaultTelegraph bool
	ProxyMode        string
	Template         string
	Format           string
	UserAgent        string
	ProxyURL         string
	TelegraphToken   string
	TelegraphAccount string
	AuthorName       string
	AuthorURL        string
}

const defaultTelegraphName = "AlonaBot RSS"
const previewCharacters = 400

// MigrateConfig 在 SDK 补默认值之前移动旧字段，已有分组中的显式值优先。
func MigrateConfig(_ context.Context, raw json.RawMessage) (json.RawMessage, error) {
	var root map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}
	for group, keys := range map[string][]string{
		"subscription": {"refresh_minutes", "allowed_users"},
		"message":      {"preview_characters", "message_format", "message_template"},
		"network":      {"max_media_mb", "proxy_url", "user_agent"},
		"telegraph":    {"telegraph_token", "telegraph_account", "telegraph_author_name", "telegraph_author_url"},
	} {
		fields, ok := root[group].(map[string]any)
		for _, key := range keys {
			value, found := root[key]
			if !found {
				continue
			}
			if !ok && root[group] != nil {
				return nil, fmt.Errorf("migrate %s: expected an object", group)
			}
			if fields == nil {
				fields = make(map[string]any)
			}
			name := strings.TrimPrefix(key, group+"_")
			if _, exists := fields[name]; !exists {
				fields[name] = value
			}
			delete(root, key)
		}
		if fields == nil {
			continue
		}
		switch group {
		case "subscription":
			delete(fields, "allowed_users")
		case "message":
			if length, ok := fields["preview_characters"].(json.Number); ok && fields["preview"] == nil {
				fields["preview"] = length.String() != "0"
			}
			delete(fields, "preview_characters")
		case "network":
			if proxy, _ := fields["proxy_url"].(string); proxy != "" && fields["proxy_mode"] == nil {
				fields["proxy_mode"] = "custom"
			}
		case "telegraph":
			// 旧版关闭自定义账号时，保存的令牌和署名并未生效。
			if fields["custom"] == false {
				for _, key := range []string{"token", "account", "author_name", "author_url"} {
					delete(fields, key)
				}
			}
			delete(fields, "custom")
		}
		root[group] = fields
	}
	return json.Marshal(root)
}

// Configure 读取框架准备后的配置。
func Configure(v config.Config) Settings {
	return Settings{
		RefreshMinutes:   int(v.Int("subscription.refresh_minutes")),
		MaxMediaMB:       int(v.Int("network.max_media_mb")),
		Preview:          v.Bool("message.preview"),
		DefaultTelegraph: v.Bool("telegraph.default_enabled"),
		ProxyMode:        v.String("network.proxy_mode"),
		Template:         v.String("message.template"),
		Format:           v.String("message.format"),
		UserAgent:        v.String("network.user_agent"),
		ProxyURL:         v.String("network.proxy_url"),
		TelegraphToken:   v.String("telegraph.token"),
		TelegraphAccount: v.String("telegraph.account"),
		AuthorName:       v.String("telegraph.author_name"),
		AuthorURL:        v.String("telegraph.author_url"),
	}
}

// Validate 检查抓取和渲染配置。
func (s Settings) Validate() error {
	if s.RefreshMinutes < 1 || int64(s.RefreshMinutes) > math.MaxInt64/int64(time.Minute) {
		return fmt.Errorf("subscription.refresh_minutes must fit a positive duration in minutes")
	}
	if s.MaxMediaMB < 1 || s.MaxMediaMB > 100 {
		return fmt.Errorf("network.max_media_mb must be between 1 and 100")
	}
	if _, err := s.proxy(); err != nil {
		return err
	}
	if !s.Preview {
		return nil
	}
	if s.Format != "html" && s.Format != "markdown" {
		return fmt.Errorf("message.format must be html or markdown")
	}
	_, err := parseTemplate(s)
	return err
}

const (
	requestTimeout  = 45 * time.Second
	downloadTimeout = 5 * time.Minute // 下载完整媒体；投递任务逐条执行，不能无限等待慢源。
)

// proxy 为订阅源、媒体和 Telegraph 选择同一代理策略。
func (s Settings) proxy() (func(*http.Request) (*url.URL, error), error) {
	switch s.ProxyMode {
	case "core":
		return http.ProxyFromEnvironment, nil
	case "none":
		return nil, nil
	case "custom":
		u, err := url.Parse(s.ProxyURL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5") || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("network.proxy_url must be an HTTP, HTTPS or SOCKS5 proxy URL")
		}
		return http.ProxyURL(u), nil
	default:
		return nil, fmt.Errorf("invalid network.proxy_mode %q", s.ProxyMode)
	}
}

// client 按当前代理配置和既有请求预算创建独立 HTTP 传输。
func (s Settings) client() (*http.Client, error) {
	proxy, err := s.proxy()
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = proxy
	return &http.Client{Transport: transport, Timeout: requestTimeout}, nil
}
