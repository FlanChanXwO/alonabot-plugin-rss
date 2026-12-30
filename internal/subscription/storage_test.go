package subscription

import (
	"testing"

	"github.com/libtnb/sqlite"
	"gorm.io/gorm"
)

func TestMigrateTelegraphDefaults(t *testing.T) {
	for _, tc := range []struct {
		name       string
		settings   Settings
		wantLegacy bool
	}{
		{"default on", Settings{DefaultTelegraph: true}, true},
		{"default off", Settings{}, false},
		{"existing account", Settings{TelegraphAccount: "rss"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(sqlite.Open(":memory:"))
			if err != nil {
				t.Fatal(err)
			}
			if err := db.AutoMigrate(&Subscription{}); err != nil {
				t.Fatal(err)
			}
			if err := db.Exec(`INSERT INTO subscriptions (session, telegraph, telegraph_pending) VALUES
 ('pending',1,1), ('on',1,0), ('off',0,0), ('legacy-on',1,NULL), ('legacy-off',0,NULL)`).Error; err != nil {
				t.Fatal(err)
			}
			want := []bool{tc.settings.DefaultTelegraph, true, false, tc.wantLegacy, false}
			for range 2 {
				if err := Migrate(t.Context(), db, tc.settings); err != nil {
					t.Fatal(err)
				}
				var rows []Subscription
				if err := db.Order("id").Find(&rows).Error; err != nil {
					t.Fatal(err)
				}
				if len(rows) != len(want) {
					t.Fatalf("got %d subscriptions", len(rows))
				}
				for i, row := range rows {
					if row.TelegraphPending || row.Telegraph != want[i] {
						t.Errorf("%s: pending=%t enabled=%t, want enabled=%t", row.Session, row.TelegraphPending, row.Telegraph, want[i])
					}
				}
				tc.settings.DefaultTelegraph = !tc.settings.DefaultTelegraph
			}
		})
	}
}
