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
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/adapter/format"
	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// TestRSSCommands 通过公开 New、真实 Core、受管 SQLite 和测试 Adapter 验证订阅到 GIF 投递。
func TestRSSCommands(t *testing.T) {
	var updated atomic.Bool
	var server *httptest.Server
	gif, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7")
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/photo" && r.URL.Query().Get("url") == "b.jpg" {
			webp, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
			if err != nil {
				t.Error(err)
			}
			w.Header().Set("Content-Type", "image/webp")
			_, _ = w.Write(webp)
			return
		}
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
	if err != nil || len(album) != 1 || len(album[0].Media) != 2 || album[0].Media[0].MIME != "image/jpeg" || album[0].Media[1].MIME != "image/webp" {
		t.Fatalf("JPEG/WebP album: %+v, %v", album, err)
	}
	if _, ok := album[0].Chain[1].(message.ImageSegment); !ok {
		t.Fatalf("expected WebP photo, got %T", album[0].Chain[1])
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
	ready := activatedContext(p)
	clock := plugintest.NewClock(time.Now().Add(time.Hour))
	h := plugintest.New(t).Adapter("telegram").Plugin(p).Config(p, `{"refresh_minutes":1}`).WithClock(clock).Start()
	ctx := <-ready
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
			// 首组已送达，后续两组仍依赖离榜条目和首图引用。
			updated.Store(false)
			for _, day := range []int{1, 8} {
				if err := subscription.Refresh(ctx, subscription.Configure(p.Config()), clock.Now().Add(time.Duration(day)*24*time.Hour)); err != nil {
					t.Fatal(err)
				}
			}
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

// activatedContext 取得测试插件的受管数据库上下文，便于按指定时间刷新而无需推进发送调度。
func activatedContext(p *sdk.Plugin) <-chan context.Context {
	ready := make(chan context.Context, 1)
	p.OnActivated(func(ctx context.Context) { ready <- ctx })
	return ready
}

// TestHistoryRetention 验证离榜计时、抓取恢复、到期删除及回榜推送。
func TestHistoryRetention(t *testing.T) {
	var feed atomic.Value
	const post = `<item><guid>post</guid><title>Ranked</title><link>https://example.org/post</link><description>Preview</description></item>`
	feed.Store(post)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		items := feed.Load().(string)
		if items == "error" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title>%s</channel></rss>`, items)
	}))
	defer server.Close()
	p := New()
	ready := activatedContext(p)
	start := time.Now().UTC().Add(time.Hour)
	h := plugintest.New(t).Plugin(p).WithClock(plugintest.NewClock(start)).Start()
	ctx := <-ready
	db, err := gormdb.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user := plugintest.User{ID: "reader"}
	chat := plugintest.Private(user.ID)
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Feed")
	refresh := func(hour int, items string, want int) subscription.Entry {
		t.Helper()
		feed.Store(items)
		if err := subscription.Refresh(ctx, subscription.Configure(p.Config()), start.Add(time.Duration(hour)*time.Hour)); err != nil {
			t.Fatal(err)
		}
		var rows []subscription.Entry
		if err := db.Find(&rows).Error; err != nil {
			t.Fatal(err)
		}
		if len(rows) != want {
			t.Fatalf("hour %d: entries = %+v, want %d", hour, rows, want)
		}
		if want == 0 {
			return subscription.Entry{}
		}
		return rows[0]
	}
	initial := refresh(0, "", 1)
	if initial.MissingSince == nil || !initial.MissingSince.Equal(start) || initial.Body != "" || initial.MediaJSON != "" {
		t.Fatalf("baseline: %+v", initial)
	}
	refresh(167, "", 1)
	if row := refresh(168, post, 1); row.ID != initial.ID || row.MissingSince != nil {
		t.Fatalf("returned at expiry: %+v", row)
	}
	const outage = 169
	refresh(outage, "", 1)
	refresh(outage+168, "error", 1)
	if row := refresh(outage+169, post, 1); row.ID != initial.ID || row.MissingSince != nil {
		t.Fatalf("recovered: %+v", row)
	}
	const missing = 339
	refresh(missing, "", 1)
	refresh(missing+167, "", 1)
	refresh(missing+168, "", 0)
	var src subscription.Source
	if err := db.First(&src).Error; err != nil || src.LatestEntryID != initial.ID {
		t.Fatalf("after expiry: %+v, %v", src, err)
	}
	if row := refresh(missing+169, post, 1); row.ID <= initial.ID || row.Body != "Preview" {
		t.Fatalf("new entry: %+v", row)
	}
	refresh(missing+170, post, 1)
	h.Trigger(p, "rss.deliver")
	if sends := h.TakeBackgroundSends(); len(sends) != 1 || !strings.Contains(sends[0].Text(), "Ranked") {
		t.Fatalf("return delivery: %+v", sends)
	}
}

// TestSharedHistory 验证暂停前积压和暂停期间新增内容按各订阅的进度清理。
func TestSharedHistory(t *testing.T) {
	var feed atomic.Value
	feed.Store("")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title>%s</channel></rss>`, feed.Load())
	}))
	defer server.Close()
	p := New()
	ready := activatedContext(p)
	now := time.Now().Add(time.Hour)
	h := plugintest.New(t).Plugin(p).WithClock(plugintest.NewClock(now)).Start()
	ctx := <-ready
	db, err := gormdb.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a, b := plugintest.User{ID: "a"}, plugintest.User{ID: "b"}
	h.Text(plugintest.Private(a.ID), a, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Feed")
	h.Text(plugintest.Private(b.ID), b, "/sub "+server.URL).RequireReply(t, "Subscribed [2] Feed")
	refresh := func(day int, items string) {
		t.Helper()
		feed.Store(items)
		if err := subscription.Refresh(ctx, subscription.Configure(p.Config()), now.Add(time.Duration(day)*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	refresh(0, `<item><guid>before</guid><title>Before</title><description>Keep</description></item>`)
	h.Text(plugintest.Private(a.ID), a, "/pauseall").RequireReply(t, "Subscription settings updated.")
	refresh(1, `<item><guid>during</guid><title>During</title><description>Shared</description></item>`)
	refresh(2, "")
	refresh(9, "")
	var rows []subscription.Entry
	if err := db.Order("id").Find(&rows).Error; err != nil || len(rows) != 2 || rows[1].Body != "Shared" {
		t.Fatalf("active reader: %+v, %v", rows, err)
	}
	h.Text(plugintest.Private(b.ID), b, "/unsub 2").RequireReply(t, "Subscription removed.")
	refresh(10, "")
	if err := db.Find(&rows).Error; err != nil || len(rows) != 1 || rows[0].Body != "Keep" {
		t.Fatalf("paused reader: %+v, %v", rows, err)
	}
	h.Text(plugintest.Private(a.ID), a, "/activeall").RequireReply(t, "Subscription settings updated.")
	h.Trigger(p, "rss.deliver")
	if sends := h.TakeBackgroundSends(); len(sends) != 1 || !strings.Contains(sends[0].Text(), "Before") {
		t.Fatalf("backlog: %+v", sends)
	}
	h.Text(plugintest.Private(a.ID), a, "/unsub 1").RequireReply(t, "Subscription removed.")
	for _, model := range []any{&subscription.Source{}, &subscription.Entry{}, &subscription.Delivery{}} {
		var count int64
		if err := db.Model(model).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("%T after final removal: %d, %v", model, count, err)
		}
	}
}
