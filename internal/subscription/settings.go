package subscription

import (
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"math"
	"net/http"
	"net/url"
	"time"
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

// Configure 读取框架准备后的配置。
func Configure(v config.Config) Settings {
	return Settings{
		RefreshMinutes: int(v.Int("refresh_minutes")), MaxMediaMB: int(v.Int("max_media_mb")),
		PreviewCharacters: int(v.Int("preview_characters")),
		Template:          v.String("message_template"), Format: v.String("message_format"),
		UserAgent: v.String("user_agent"), ProxyURL: v.String("proxy_url"),
		TelegraphToken: v.String("telegraph_token"), TelegraphAccount: v.String("telegraph_account"),
		AuthorName: v.String("telegraph_author_name"), AuthorURL: v.String("telegraph_author_url"),
	}
}

// Validate 检查抓取和渲染配置。
func (s Settings) Validate() error {
	if s.RefreshMinutes < 1 || int64(s.RefreshMinutes) > math.MaxInt64/int64(time.Minute) {
		return fmt.Errorf("refresh_minutes must fit a positive duration in minutes")
	}
	if s.MaxMediaMB < 1 || s.MaxMediaMB > 100 {
		return fmt.Errorf("max_media_mb must be between 1 and 100")
	}
	if s.PreviewCharacters < 0 {
		return fmt.Errorf("preview_characters must be nonnegative")
	}
	if s.Format != "html" && s.Format != "markdown" {
		return fmt.Errorf("message_format must be html or markdown")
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
