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
	RefreshMinutes    int
	MaxMediaMB        int
	PreviewCharacters int
	Template          string
	Format            string
	UserAgent         string
	ProxyURL          string
	TelegraphToken    string
	TelegraphAccount  string
	AuthorName        string
	AuthorURL         string
}

const defaultTelegraphName = "AlonaBot RSS"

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
		if fields != nil {
			if group == "telegraph" && fields["custom"] == nil {
				author, hasAuthor := fields["author_name"]
				fields["custom"] = hasAuthor && author != defaultTelegraphName
				for _, name := range []string{"token", "account", "author_url"} {
					if v := fields[name]; v != nil && v != "" {
						fields["custom"] = true
					}
				}
			}
			root[group] = fields
		}
	}
	return json.Marshal(root)
}

// Configure 读取框架准备后的配置。
func Configure(v config.Config) Settings {
	s := Settings{
		RefreshMinutes:    int(v.Int("subscription.refresh_minutes")),
		MaxMediaMB:        int(v.Int("network.max_media_mb")),
		PreviewCharacters: int(v.Int("message.preview_characters")),
		Template:          v.String("message.template"),
		Format:            v.String("message.format"),
		UserAgent:         v.String("network.user_agent"),
		ProxyURL:          v.String("network.proxy_url"),
		AuthorName:        defaultTelegraphName,
	}
	if v.Bool("telegraph.custom") {
		s.TelegraphToken = v.String("telegraph.token")
		s.TelegraphAccount = v.String("telegraph.account")
		s.AuthorName = v.String("telegraph.author_name")
		s.AuthorURL = v.String("telegraph.author_url")
	}
	return s
}

// Validate 检查抓取和渲染配置。
func (s Settings) Validate() error {
	if s.RefreshMinutes < 1 || int64(s.RefreshMinutes) > math.MaxInt64/int64(time.Minute) {
		return fmt.Errorf("subscription.refresh_minutes must fit a positive duration in minutes")
	}
	if s.MaxMediaMB < 1 || s.MaxMediaMB > 100 {
		return fmt.Errorf("network.max_media_mb must be between 1 and 100")
	}
	if s.PreviewCharacters < 0 {
		return fmt.Errorf("message.preview_characters must be nonnegative")
	}
	if s.Format != "html" && s.Format != "markdown" {
		return fmt.Errorf("message.format must be html or markdown")
	}
	if s.ProxyURL != "" {
		u, e := url.ParseRequestURI(s.ProxyURL)
		if e != nil {
			return fmt.Errorf("parse proxy URL: %w", e)
		}
		if u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" {
			return fmt.Errorf("unsupported proxy scheme %q", u.Scheme)
		}
	}
	_, err := parseTemplate(s)
	return err
}

const (
	requestTimeout  = 45 * time.Second
	downloadTimeout = 5 * time.Minute // 下载完整媒体；投递任务逐条执行，不能无限等待慢源。
)

// client 按当前代理配置和既有请求预算创建独立 HTTP 传输。
func (s Settings) client() (*http.Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if s.ProxyURL != "" {
		proxy, err := url.Parse(s.ProxyURL)
		if err != nil {
			return nil, err
		}
		transport.Proxy = http.ProxyURL(proxy)
	}
	return &http.Client{Transport: transport, Timeout: requestTimeout}, nil
}
