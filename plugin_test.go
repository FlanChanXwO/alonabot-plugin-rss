package plugin

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/adapter/format"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// TestRSSCommands 通过公开 New、真实 Core、受管 SQLite 和测试 Adapter 验证订阅到 GIF 投递。
func TestRSSCommands(t *testing.T) {
	var updated atomic.Bool
	var server *httptest.Server
	gif, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7")
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/photo" {
			w.Header().Set("Content-Type", "image/jpeg")
			if err := jpeg.Encode(w, image.NewGray(image.Rect(0, 0, 1, 1)), nil); err != nil {
				t.Error(err)
			}
			return
		}
		if r.URL.Path == "/animation" {
			w.Header().Set("Content-Type", "image/gif")
			_, _ = w.Write(gif)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		extra := ""
		if updated.Load() {
			extra = fmt.Sprintf("<item><guid>new</guid><title>New article</title><link>https://example.com/new</link><description><![CDATA[<p>New article</p><p>Article preview</p><img src=\"%[1]s/animation?url=art.gif\"><img src=\"%[1]s/photo?url=a.jpg\"><img src=\"%[1]s/photo?url=b.jpg\">]]></description></item>", server.URL)
		}
		_, _ = fmt.Fprintf(w, "<rss version=\"2.0\"><channel><title>Test feed</title><link>https://example.com</link><description>RSS integration</description>%s<item><guid>baseline</guid><title>Old article</title><link>https://example.com/old</link></item></channel></rss>", extra)
	}))
	defer server.Close()
	p := New()
	clock := plugintest.NewClock(time.Now().Add(time.Hour))
	h := plugintest.New(t).Plugin(p).Config(p, `{"subscription":{"refresh_minutes":1},"telegraph":{"default_enabled":false}}`).WithClock(clock).Start()
	user := plugintest.User{ID: "reader"}
	chat := plugintest.Private(user.ID)
	// 未填写尾参时由业务返回用法，而不是被 SDK 拦截；目标频道仍参与鉴权。
	h.Text(chat, user, "/sub").RequireReply(t, "Usage: /sub <RSS URL> [-100… channel ID]")
	h.Text(chat, user, "/list @first @second").RequireReply(t, "Operation failed: only one explicit channel is allowed")
	h.Text(plugintest.Group("group"), user, "/list").RequireReply(t, "Operation failed: chat administrator permission required")
	h.Text(chat, user, "/ping").RequireReply(t, "pong")
	if help := h.Text(chat, user, "/rsshelp"); len(help.Sends) != 1 || !strings.Contains(help.Sends[0].Text(), "RSS commands") {
		t.Fatalf("rsshelp reply: %+v", help)
	}
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Test feed")
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Already subscribed [1] Test feed")
	h.Text(plugintest.Private("other"), plugintest.User{ID: "other"}, "/list").RequireReply(t, "No subscriptions in this conversation.")
	h.Text(chat, user, "/setfeedtag 1 news  updates").RequireReply(t, "Subscription settings updated.")
	rows := h.Text(chat, user, "/list")
	if len(rows.Sends) != 1 || !strings.Contains(rows.Sends[0].Text(), "#news #updates") {
		t.Fatalf("multiword raw tail lost: %+v", rows)
	}
	settings := h.Text(chat, user, "/set 1")
	if len(settings.Sends) != 1 {
		t.Fatalf("settings sends: %+v", settings)
	}
	enabled := h.Click(user, settings.Sends[0], "rss.telegraph")
	if len(enabled.Sends) != 1 || !strings.Contains(enabled.Sends[0].Text(), "Telegraph: On") {
		t.Fatalf("enable public pages: %+v", enabled)
	}
	disabled := h.Click(user, enabled.Sends[0], "rss.telegraph")
	if len(disabled.Sends) != 1 || !strings.Contains(disabled.Sends[0].Text(), "Telegraph: Off") {
		t.Fatalf("disable public pages: %+v", disabled)
	}
	paused := h.Click(user, disabled.Sends[0], "rss.pause")
	if len(paused.Sends) != 1 || !strings.Contains(paused.Sends[0].Text(), "Paused") {
		t.Fatalf("pause callback: %+v", paused)
	}
	resumed := h.Click(user, paused.Sends[0], "rss.pause")
	if len(resumed.Sends) != 1 || !strings.Contains(resumed.Sends[0].Text(), "Active") {
		t.Fatalf("resume callback: %+v", resumed)
	}
	h.Text(chat, user, "/setinterval 1 1").RequireReply(t, "Subscription settings updated.")
	updated.Store(true)
	refreshed := h.Trigger(p, "rss.refresh")
	for _, outcome := range refreshed.Outcomes {
		if outcome.Err != nil {
			t.Fatalf("refresh: %v", outcome.Err)
		}
	}
	delivered := h.Trigger(p, "rss.deliver")
	for _, outcome := range delivered.Outcomes {
		if outcome.Err != nil {
			t.Fatalf("delivery: %v", outcome.Err)
		}
	}
	sends := h.TakeBackgroundSends()
	if len(sends) != 1 {
		t.Fatalf("delivery sends: %+v", sends)
	}
	imagePart, ok := sends[0].Chain[0].(message.ImageSegment)
	if !ok || imagePart.Caption != "Test feed\nNew article\nArticle preview\n#news #updates\nhttps://example.com/new" || len(sends[0].Chain) != 2 {
		t.Fatalf("GIF caption: %+v", sends[0].Chain)
	}
	keys := sends[0].Chain[1].(message.ButtonsSegment).Rows[0]
	if len(keys) != 1 {
		t.Fatalf("delivery buttons: %+v", keys)
	}
	panel := h.Click(user, sends[0], "rss.delivery_settings")
	if len(panel.Sends) != 1 || panel.Sends[0].Op != "send" || !strings.Contains(panel.Sends[0].Text(), "Test feed") {
		t.Fatalf("delivery settings: %+v", panel)
	}
	if len(sends[0].Media) != 1 || sends[0].Media[0].MIME != "image/gif" || string(sends[0].Media[0].Data) != string(gif) {
		t.Fatalf("GIF upload: %+v", sends[0].Media)
	}
	h.Trigger(p, "rss.deliver")
	if repeated := h.TakeBackgroundSends(); len(repeated) != 0 {
		t.Fatalf("duplicate delivery: %+v", repeated)
	}
	clock.Advance(4 * time.Second)
	album, err := h.WaitBackgroundSends(t.Context(), 1)
	if err != nil || len(album) != 1 || len(album[0].Media) != 2 || album[0].Media[0].MIME != "image/jpeg" || album[0].Media[1].MIME != "image/jpeg" {
		t.Fatalf("JPEG album: %+v, %v", album, err)
	}
	exported := h.Text(chat, user, "/export")
	if len(exported.Sends) != 1 || len(exported.Sends[0].Media) != 1 || !strings.Contains(string(exported.Sends[0].Media[0].Data), server.URL) {
		t.Fatalf("OPML export: %+v", exported)
	}
	h.Text(chat, user, "/unsub 1").RequireReply(t, "Subscription removed.")
	h.Text(chat, user, "/list").RequireReply(t, "No subscriptions in this conversation.")
}

// TestTelegramDelivery 验证 Telegram 适配器声明 HTML 格式后，媒体说明使用折叠引用并附原文按钮。
func TestTelegramDelivery(t *testing.T) {
	var updated atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		extra := ""
		if updated.Load() {
			extra = `<item><guid>new</guid><title>A &amp; B</title><link>https://example.com/new?a=1&amp;b=2</link><description><![CDATA[1 &lt; 2<img src="https://example.com/a.jpg">]]></description></item>`
		}
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title>%s<item><guid>old</guid><title>Old</title></item></channel></rss>`, extra)
	}))
	defer server.Close()
	type payload struct {
		Text string `json:"text"`
	}
	html := format.Define[payload](adapter.Namespace("telegram")).Name("html")
	p := New()
	h := plugintest.New(t).Adapter("telegram", html.Directions(false, true)).Plugin(p).
		Config(p, `{"refresh_minutes":1}`).WithClock(plugintest.NewClock(time.Now().Add(time.Hour))).Start()
	user := plugintest.User{ID: "1"}
	h.Text(plugintest.Private(user.ID), user, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Feed")
	updated.Store(true)
	h.Trigger(p, "rss.refresh")
	h.Trigger(p, "rss.deliver")
	sends := h.TakeBackgroundSends()
	if len(sends) != 1 || len(sends[0].Chain) != 3 {
		t.Fatalf("delivery: %+v", sends)
	}
	body, err := html.Decode(sends[0].Chain[1])
	want := "<b>Feed</b>\n<a href=\"https://example.com/new?a=1&amp;b=2\">A &amp; B</a>\n<blockquote expandable>1 &lt; 2</blockquote>"
	if err != nil || body.Text != want {
		t.Fatalf("caption: %q, %v", body.Text, err)
	}
	if keys := sends[0].Chain[2].(message.ButtonsSegment).Rows[0]; len(keys) != 2 || keys[0].URL != "https://example.com/new?a=1&b=2" {
		t.Fatalf("buttons: %+v", keys)
	}
}

// TestSubscribeTimeoutReply 验证慢源未响应时，命令仍有时间发送失败提示。
func TestSubscribeTimeoutReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	h := plugintest.New(t).Plugin(New()).Start()
	user := plugintest.User{ID: "reader"}
	start := time.Now()
	h.Text(plugintest.Private(user.ID), user, "/sub "+server.URL).RequireReply(t, "Operation failed: The feed did not respond in time. Please try again later.")
	if elapsed := time.Since(start); elapsed >= 30*time.Second {
		t.Fatalf("reply arrived after command deadline: %s", elapsed)
	}
}

// TestTelegramAlbums 验证独立调度的相册按序送达，续组都引用同一条首图消息。
func TestTelegramAlbums(t *testing.T) {
	var updated atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var images strings.Builder
		if updated.Load() {
			for i := range 21 {
				fmt.Fprintf(&images, `<img src="https://example.com/%d.jpg">`, i)
			}
		}
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title><item><guid>%t</guid><title>Photos</title><description><![CDATA[%s]]></description></item></channel></rss>`, updated.Load(), images.String())
	}))
	defer server.Close()
	p := New()
	clock := plugintest.NewClock(time.Now().Add(time.Hour))
	h := plugintest.New(t).Adapter("telegram").Plugin(p).Config(p, `{"refresh_minutes":1}`).WithClock(clock).Start()
	user := plugintest.User{ID: "1"}
	chat := plugintest.Private(user.ID)
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Feed")
	panel := h.Text(chat, user, "/set 1")
	if !strings.Contains(panel.Sends[0].Text(), "Telegraph: On") {
		t.Fatal(panel.Sends[0].Text())
	}
	h.Click(user, panel.Sends[0], "rss.telegraph")
	updated.Store(true)
	h.Trigger(p, "rss.refresh")
	h.Trigger(p, "rss.deliver")
	var first string
	until := clock.Now().Add(2 * time.Minute)
	photo := 0
	for group, size := range []int{10, 9, 2} {
		// 每次推进一个投递周期，避免异步调度器合并中间的多次到期通知。
		sends := h.TakeBackgroundSends()
		for len(sends) == 0 && group > 0 && clock.Now().Before(until) {
			clock.Advance(3500 * time.Millisecond)
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
			var err error
			sends, err = h.WaitBackgroundSends(ctx, 1)
			cancel()
			if err != nil && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
		}
		if len(sends) != 1 {
			t.Fatalf("group %d: %v", group, sends)
		}
		chain := sends[0].Chain
		if group == 0 {
			first = sends[0].Result.Ref()
			if first == "" || len(chain) != size {
				t.Fatalf("first album: %+v", sends[0])
			}
		} else if len(chain) != size+1 || chain[size].(message.ReferenceSegment).Ref != first {
			t.Fatalf("group %d: %+v", group, chain)
		}
		for _, segment := range chain[:size] {
			image := segment.(message.ImageSegment)
			if image.Source.HTTPSURL != fmt.Sprintf("https://example.com/%d.jpg", photo) || (image.Caption != "") != (photo == 0) {
				t.Fatalf("photo %d: %+v", photo, image)
			}
			photo++
		}
	}
}

// TestLinkOnly 验证关闭预览时只发送原文链接，跳过模板、媒体下载和公开发布。
func TestLinkOnly(t *testing.T) {
	var updated atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed" || r.Method != http.MethodGet {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		extra := ""
		if updated.Load() {
			extra = `<item><guid>new</guid><title>Article</title><link>https://example.org/a?x=1&amp;y=2</link><description><![CDATA[` + strings.Repeat("文", 401) + `<img src="http://feed.invalid/photo.jpg">]]></description></item>`
		}
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title>%s<item><guid>old</guid><title>Old</title></item></channel></rss>`, extra)
	}))
	defer server.Close()
	p := New()
	cfg := fmt.Sprintf(`{"message":{"preview":false,"template":"unused"},"network":{"proxy_mode":"custom","proxy_url":%q}}`, server.URL)
	h := plugintest.New(t).Adapter("telegram").Plugin(p).Config(p, cfg).WithClock(plugintest.NewClock(time.Now().Add(time.Hour))).Start()
	h.Text(plugintest.Private("1"), plugintest.User{ID: "1"}, "/sub http://feed.invalid/feed").RequireReply(t, "Subscribed [1] Feed")
	updated.Store(true)
	h.Trigger(p, "rss.refresh")
	h.Trigger(p, "rss.deliver")
	sends := h.TakeBackgroundSends()
	if len(sends) != 1 || len(sends[0].Chain) != 1 || sends[0].Text() != "https://example.org/a?x=1&y=2" {
		t.Fatalf("link-only delivery: %+v", sends)
	}
}
