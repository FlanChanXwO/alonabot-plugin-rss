package button

import "github.com/AlonaBot/AlonaBot/sdk"

// Register 将订阅设置、删除和取消按钮绑定到 p，沿用已发消息中的 action 名称。
func Register(p *sdk.Plugin) {
	p.OnButton(SelectAction).Handle(SelectFeed)
	p.OnButton(PauseAction).Handle(TogglePause)
	p.OnButton(TelegraphAction).Handle(ToggleTelegraph)
	p.OnButton(TagAction).Handle(SetTag)
	p.OnButton(RemoveAction).Handle(Remove)
	p.OnButton(ClearAction).Handle(Clear)
	p.OnButton(CancelAction).Handle(Cancel)
}
