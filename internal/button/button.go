package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

// Register 将订阅设置、删除和取消按钮绑定到 p，沿用已发消息中的 action 名称。
func Register(p *sdk.Plugin) {
	p.OnButton(subscription.DeliverySettings).Handle(openDeliverySettings)
	p.OnButton(SelectAction).Handle(SelectFeed)
	p.OnButton(PauseAction).Handle(TogglePause)
	p.OnButton(TelegraphAction).Handle(ToggleTelegraph)
	p.OnButton(pageAction).Handle(showPage)
	p.OnButton(intervalAction).Handle(interval)
	tags := &tagPrompts{}
	p.OnButton(TagAction).Handle(tags.setTag)
	p.OnButton(clearTagAction).Handle(tags.clear)
	p.OnButton(cancelTagAction).Handle(tags.cancel)
	p.OnButton(RemoveAction).Handle(confirmRemove)
	p.OnButton(confirmRemoveAction).Handle(Remove)
	p.OnButton(ClearAction).Handle(Clear)
	p.OnButton(CancelAction).Handle(Cancel)
}
