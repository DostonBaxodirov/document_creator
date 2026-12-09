package storage

import (
	"io/fs"
	"testing"

	"github.com/pressly/goose/v3"
)

// TestMigrateSessionPhotos: 00008 migratsiyasi rasmli (va maxsus) dizayn
// tanlangan taqdimot sessiyalarini rasmli rejimda deb belgilaydi, dizayn
// tanlash bosqichidagi taqdimotlarni rejim savoliga qaytaradi, boshqa
// sessiyalarga tegmaydi.
func TestMigrateSessionPhotos(t *testing.T) {
	db, _ := emptyTestDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, fsys, goose.WithDisableGlobalRegistry(true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 7); err != nil {
		t.Fatalf("00007 gacha migratsiya: %v", err)
	}
	rows := []struct {
		user                    int64
		workType, design, state string
	}{
		{1, "presentation", "okean", "await_confirm"},    // rasmli dizayn → rasmli
		{2, "presentation", "custom", "await_tariff"},    // maxsus dizayn → rasmli
		{3, "presentation", "akademik", "await_student"}, // rasmsiz dizayn → rasmsiz
		{4, "presentation", "", "await_design"},          // dizayn tanlanmoqda → rejim savoli
		{5, "independent", "custom", "await_design"},     // Word ish — o'zgarmaydi
	}
	for _, r := range rows {
		if err := db.Exec(`INSERT INTO sessions (user_id, chat_id, state, work_type, design, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, now(), now())`, r.user, r.user, r.state, r.workType, r.design).Error; err != nil {
			t.Fatalf("sessiya %d: %v", r.user, err)
		}
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migratsiya: %v", err)
	}
	want := map[int64]struct {
		photos bool
		state  string
	}{
		1: {true, "await_confirm"},
		2: {true, "await_tariff"},
		3: {false, "await_student"},
		4: {false, "await_photos"},
		5: {false, "await_design"},
	}
	var got []Session
	if err := db.Order("user_id").Find(&got).Error; err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("%d ta sessiya, kutilgan %d", len(got), len(want))
	}
	for _, s := range got {
		w := want[s.UserID]
		if s.WithPhotos != w.photos || s.State != w.state {
			t.Errorf("sessiya %d: with_photos=%v state=%q, kutilgan %v %q", s.UserID, s.WithPhotos, s.State, w.photos, w.state)
		}
	}
}
