package plugin

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/plugintest"
)

// TestRSSCommands 通过公开 New、真实 Core、受管 SQLite 和测试 Adapter 验证订阅到 GIF 投递。
func TestRSSCommands(t *testing.T) {
	var updated atomic.Bool
	var server *httptest.Server
	gif, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7")
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/animation" {
			w.Header().Set("Content-Type", "image/gif")
			_, _ = w.Write(gif)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		extra := ""
		if updated.Load() {
			extra = fmt.Sprintf("<item><guid>new</guid><title>New article</title><link>https://example.com/new</link><description><![CDATA[<p>Article preview</p><img src=\"%s/animation\">]]></description></item>", server.URL)
		}
		_, _ = fmt.Fprintf(w, "<rss version=\"2.0\"><channel><title>Test feed</title><link>https://example.com</link><description>RSS integration</description>%s<item><guid>baseline</guid><title>Old article</title><link>https://example.com/old</link></item></channel></rss>", extra)
	}))
	defer server.Close()
	p := New()
	clock := plugintest.NewClock(time.Now().Add(time.Hour))
	h := plugintest.Start(t, plugintest.Plugin(p), plugintest.Config(p, `{"refresh_minutes":1}`), plugintest.WithClock(clock))
	user := plugintest.User{ID: "reader"}
	chat := plugintest.Private(user.ID)
	h.Text(chat, user, "/ping").RequireReply(t, "pong")
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Subscribed [1] Test feed")
	h.Text(chat, user, "/sub "+server.URL).RequireReply(t, "Already subscribed [1] Test feed")
	h.Text(plugintest.Private("other"), plugintest.User{ID: "other"}, "/list").RequireReply(t, "No subscriptions in this conversation.")
	h.Text(chat, user, "/setfeedtag 1 news").RequireReply(t, "Subscription settings updated.")
	settings := h.Text(chat, user, "/set 1")
	if len(settings.Sends) != 1 {
		t.Fatalf("settings sends: %+v", settings)
	}
	paused := h.Click(user, settings.Sends[0], "rss.pause")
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
	if len(delivered.Sends) != 1 {
		t.Fatalf("delivery sends: %+v", delivered)
	}
	if !strings.Contains(fmt.Sprint(delivered.Sends[0].Chain), "New article") {
		t.Fatalf("missing article caption: %+v", delivered.Sends[0])
	}
	if len(delivered.Sends[0].Media) != 1 || string(delivered.Sends[0].Media[0].Data) != string(gif) {
		t.Fatalf("GIF upload: %+v", delivered.Sends[0].Media)
	}
	repeated := h.Trigger(p, "rss.deliver")
	if len(repeated.Sends) != 0 {
		t.Fatalf("duplicate delivery: %+v", repeated.Sends)
	}
	exported := h.Text(chat, user, "/export")
	if len(exported.Sends) != 1 || len(exported.Sends[0].Media) != 1 || !strings.Contains(string(exported.Sends[0].Media[0].Data), server.URL) {
		t.Fatalf("OPML export: %+v", exported)
	}
	h.Text(chat, user, "/unsub 1").RequireReply(t, "Subscription removed.")
	h.Text(chat, user, "/list").RequireReply(t, "No subscriptions in this conversation.")
}
