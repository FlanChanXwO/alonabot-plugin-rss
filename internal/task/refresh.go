// Package task 将框架调度入口连接到 RSS 业务，同一插件的同类任务串行执行。
package task

import (
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Register 为 p 创建独立的刷新与投递任务；同类任务仅在本插件实例内串行。
func Register(p *sdk.Plugin) {
	poller := &Poller{}
	dispatcher := &Dispatcher{}
	p.Every("rss.refresh", time.Minute).Handle(poller.Refresh)
	p.Every("rss.deliver", subscription.SendInterval).Handle(dispatcher.Deliver)
}

// Poller 持有一个插件实例的刷新互斥锁。
type Poller struct{ mu sync.Mutex }

// Refresh 抓取到期源并保存条目。
func (p *Poller) Refresh(c *sdk.TaskContext) error {
	p.mu.Lock()
	defer p.mu.Unlock() // 防止同一实例的手动触发与定时触发同时刷新源。
	return subscription.Refresh(c, subscription.Configure(c.Config()), c.Event().OccurredAt)
}

// Dispatcher 串行提交一个插件实例的投递步骤。
type Dispatcher struct{ mu sync.Mutex }

// Deliver 执行一项投递并保存平台回执。
func (d *Dispatcher) Deliver(c *sdk.TaskContext) error {
	d.mu.Lock()
	defer d.mu.Unlock() // 一次只向平台提交一个投递步骤，进度落库后再处理下一次。
	return subscription.Deliver(c, subscription.Configure(c.Config()), c.Event().OccurredAt)
}
