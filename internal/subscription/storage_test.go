package subscription

import "testing"

func TestPublishesTelegraphUsesSubscriptionSetting(t *testing.T) {
	for _, tc := range []struct {
		name    string
		setting Subscription
		want    bool
	}{
		{name: "enabled pending migration", setting: Subscription{Telegraph: true, TelegraphPending: true}, want: false},
		{name: "enabled confirmed", setting: Subscription{Telegraph: true}, want: true},
		{name: "disabled", setting: Subscription{TelegraphPending: true}, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.setting.PublishesTelegraph(); got != tc.want {
				t.Fatalf("PublishesTelegraph() = %v, want %v", got, tc.want)
			}
		})
	}
}
