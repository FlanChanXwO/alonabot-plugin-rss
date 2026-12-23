package button

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	sdkbutton "github.com/AlonaBot/AlonaBot/sdk/button"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-rss/internal/subscription"
)

var intervalAction = sdkbutton.Button[Value]("rss.interval")

// interval 未携带分钟数时展示选项，选择后返回原面板。
func interval(c *sdk.ButtonContext, value Value) error {
	row, err := authorize(c, value)
	if err != nil {
		return failure(c, err)
	}
	if value.Minutes != 0 {
		if err = subscription.SetInterval(c, value.Target, row.ID, value.Minutes); err != nil {
			return failure(c, err)
		}
		value.Minutes = 0
		return SelectFeed(c, value)
	}
	var choices []message.Button
	for _, n := range []int{1, 5, 10, 30, 60, 180} {
		label := c.T("minutes", "n", n)
		if row.IntervalMinutes == n {
			label = "✓ " + label
		}
		option := value
		option.Minutes = n
		choices = append(choices, intervalAction.Button(label, option))
	}
	_, err = c.Edit(c.Event().Ref(), message.Chain{message.Text(c.T("current_interval", "minutes", row.IntervalMinutes)), message.Buttons(choices[:3], choices[3:], []message.Button{SelectAction.Button(c.T("cancel"), value)})})
	return err
}
