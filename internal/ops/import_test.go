package ops

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImportUsesOnlySelectedSource(t *testing.T) {
	f, now := chatFixture(t)
	f.card(third, "unrelated", s2, "Other account", now, "")
	plan, err := f.PlanImport(f.list("personal"), f.list("work"))
	must(t, err)
	if len(plan.Steps) != 1 || plan.Steps[0].Chat.ID != "local_c3" || plan.From.Account != pers {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	_, err = f.Apply(plan)
	must(t, err)
	if _, err = os.Stat(filepath.Join(f.listDir(work), "local_unrelated.json")); !os.IsNotExist(err) {
		t.Fatal("import included an unrelated account")
	}
}

func TestStatusCountsUniqueChatIDsAcrossLists(t *testing.T) {
	f, _ := chatFixture(t)
	original := filepath.Join(f.listDir(work), "local_c1.json")
	data, err := os.ReadFile(original)
	must(t, err)
	other := filepath.Join(filepath.Dir(f.listDir(work)), "other-org")
	must(t, os.MkdirAll(other, 0700))
	must(t, os.WriteFile(filepath.Join(other, "local_c1.json"), data, 0600))
	st, err := f.Status()
	must(t, err)
	for _, p := range st.Profiles {
		if p.Account == work && p.Chats != 2 {
			t.Fatalf("duplicate list inflated count: %+v", p)
		}
	}
}
