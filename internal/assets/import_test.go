package assets

import (
	"path/filepath"
	"testing"

	"servego/internal/database"
)

func importStore(t *testing.T) Store {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "assets.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return Store{DB: db}
}

func sampleAsset(name, provider string) Server {
	return Server{
		Name: name, Provider: provider, Status: "active", SSHPort: 22,
		Addresses: []Address{{Value: "2001:0db8::1"}},
		Billing:   Billing{Currency: "JPY", AmountMinor: 1500, Period: "monthly", DueOn: "2028-02-29", ExpiresOn: "2028-03-01"},
	}
}

func assertAssetCounts(t *testing.T, st Store, want int) {
	t.Helper()
	for _, table := range []string{"servers", "billing", "addresses", "audit_logs"} {
		var count int
		if err := st.DB.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != want {
			t.Errorf("%s: got %d rows, want %d", table, count, want)
		}
	}
}

func TestImportPreviewCommitAndReplay(t *testing.T) {
	st := importStore(t)
	rows := []Server{sampleAsset(" tokyo ", "Alpha"), sampleAsset("tokyo", "Beta")}
	rows[1].Status = "archived"
	if issues, err := st.Import(t.Context(), rows, false); err != nil || len(issues) != 0 {
		t.Fatalf("preview: %v %v", issues, err)
	}
	assertAssetCounts(t, st, 0)
	if issues, err := st.Import(t.Context(), rows, true); err != nil || len(issues) != 0 {
		t.Fatalf("commit: %v %v", issues, err)
	}
	assertAssetCounts(t, st, 2)
	saved, err := st.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, server := range saved {
		if server.Name != "tokyo" || server.Addresses[0].Value != "2001:db8::1" || server.Billing != rows[0].Billing {
			t.Fatalf("unexpected asset: %+v", server)
		}
	}
	rows[1].Name, rows[1].Provider = "TOKYO", " beta "
	if issues, err := st.Import(t.Context(), rows, true); err != nil || len(issues) != 2 {
		t.Fatalf("replay: %v %v", issues, err)
	}
	assertAssetCounts(t, st, 2)
}

func TestImportReportsRowsAndRechecksSnapshot(t *testing.T) {
	st := importStore(t)
	rows := []Server{sampleAsset("edge", "Alpha"), sampleAsset("Edge", "alpha"), sampleAsset("lab", "Beta")}
	rows[2].Billing.DueOn = "2027-02-29"
	issues, err := st.Import(t.Context(), rows, true)
	if err != nil || len(issues) != 2 || issues[0].Index != 1 || issues[1].Index != 2 {
		t.Fatalf("validation: %v %v", issues, err)
	}
	assertAssetCounts(t, st, 0)
	rows = []Server{sampleAsset("edge", "Alpha"), sampleAsset("lab", "Beta")}
	if issues, err = st.Import(t.Context(), rows, false); err != nil || len(issues) != 0 {
		t.Fatalf("preview: %v %v", issues, err)
	}
	if _, err = st.Save(t.Context(), rows[1], true); err != nil {
		t.Fatal(err)
	}
	if issues, err = st.Import(t.Context(), rows, true); err != nil || len(issues) != 1 || issues[0].Index != 1 {
		t.Fatalf("concurrent change: %v %v", issues, err)
	}
	assertAssetCounts(t, st, 1)
}

func TestImportRollsBackOnWriteError(t *testing.T) {
	st := importStore(t)
	_, err := st.DB.Exec(`CREATE TRIGGER fail_second BEFORE INSERT ON servers
		WHEN NEW.name='lab' BEGIN SELECT RAISE(ABORT,'test write failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	rows := []Server{sampleAsset("edge", "Alpha"), sampleAsset("lab", "Beta")}
	if _, err = st.Import(t.Context(), rows, true); err == nil {
		t.Fatal("expected write error")
	}
	assertAssetCounts(t, st, 0)
}
