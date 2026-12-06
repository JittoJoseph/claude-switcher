package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/JittoJoseph/claude-switcher/v3/internal/i18n"
	"github.com/charmbracelet/x/ansi"
)

// m on the account in use shows the plan's counts, then copies the other account's chats in.
func TestMergeBringsChats(t *testing.T) {
	env, _ := fixture(t)
	a := newTestApp(t, env, 100, 30)
	a.Update(press(a, "m")()) // work has one chat list, so the plan is worked out at once
	if a.dialog == nil || !strings.Contains(a.dialog.body, i18n.T("ui.merge.counts", "new", 2, "updated", 0, "newer", 0)) {
		t.Fatalf("m should show the plan's counts first; dialog %+v", a.dialog)
	}
	press(a, "y")
	a.Update(a.runner.try()())
	if a.runner != nil || !strings.Contains(a.toast.text, "2") {
		t.Fatalf("the merge should finish with a toast; runner %v, toast %q", a.runner, a.toast.text)
	}
	cards, err := os.ReadDir(filepath.Join(env.Install.DataDir, "claude-code-sessions", workID, orgID))
	if err != nil || len(cards) != 5 {
		t.Errorf("work's list holds %d cards (%v), want its 3 plus personal's 2", len(cards), err)
	}
}

// A plan that arrives after the user started something else is dropped, never opened over it.
func TestLateMergePlanIsDropped(t *testing.T) {
	env, _ := fixture(t)
	a := newTestApp(t, env, 100, 30)
	plan := press(a, "m")
	press(a, "left", "enter") // switch to personal meanwhile
	a.Update(plan())
	if a.dialog != nil {
		t.Errorf("a late plan opened %q over the switch", a.dialog.title)
	}
}

// Rename keeps the focus on the renamed card although it moves; remove asks first, with Cancel
// focused.
func TestRenameAndRemove(t *testing.T) {
	env, _ := fixture(t)
	a := newTestApp(t, env, 100, 30)
	s := a.screens[0].(*accountsScreen)
	s.focus = 0 // client
	press(a, "r")
	a.dialog.input.SetValue("zeta")
	a.Update(press(a, "enter")())
	a.Update(a.Refresh()())
	if _, ok := env.Vault.Find("zeta"); !ok || a.toast.text != i18n.T("ui.rename.done", "old", "client", "name", "zeta") {
		t.Fatalf("client should be renamed to zeta; toast %q", a.toast.text)
	}
	if ps := s.profiles(a.Ctx); ps[s.focus].Name != "zeta" {
		t.Errorf("focus is on %q, want the renamed zeta", ps[s.focus].Name)
	}

	s.focus = 0 // personal
	if press(a, "d", "enter") != nil || a.dialog != nil {
		t.Fatal("enter on the remove question should take the focused Cancel")
	}
	a.Update(press(a, "d", "y")())
	if _, ok := env.Vault.Find("personal"); ok {
		t.Error("y should remove personal")
	}
}

// A box taller than a short window drops its blank lines so its buttons stay on screen.
func TestTallDialogFits(t *testing.T) {
	env, _ := fixture(t)
	a := newTestApp(t, env, 60, 18)
	press(a, "n", "!", "x", "enter")
	if a.dialog == nil || a.dialog.problem == "" {
		t.Fatal("a bad name should keep the dialog open with the problem")
	}
	checkFrame(t, a)
	box := a.dialog.view(a.Ctx, a.Width, a.Height-2)
	last := ansi.Strip(box[strings.LastIndex(box, "\n")+1:])
	if h := lipgloss.Height(box); h > a.Height-2 || !strings.Contains(last, "╰") {
		t.Errorf("the box is %d rows for %d, last row %q:\n%s", h, a.Height-2, last, ansi.Strip(box))
	}
	if text := strings.Join(screen(a), "\n"); !strings.Contains(text, i18n.T("action.add")) {
		t.Errorf("the Add button should stay on screen:\n%s", text)
	}
}

// A slow status read that returns after a newer one never replaces it.
func TestOlderStatusIsIgnored(t *testing.T) {
	env, _ := fixture(t)
	a := newTestApp(t, env, 100, 30)
	older := a.Refresh()()
	if err := env.Vault.SetCurrent("personal"); err != nil {
		t.Fatal(err)
	}
	a.Update(a.Refresh()())
	a.Update(older)
	if a.Status.Current != "personal" {
		t.Errorf("status shows %q after an older read, want personal", a.Status.Current)
	}
}

// Multi-list destinations remain a choice even when the cached hint matches.
func TestImportShowsSourceAndDestinationAndCachedHint(t *testing.T) {
	env, _ := fixture(t)
	root := filepath.Join(env.Install.DataDir, "claude-code-sessions")
	put(t, filepath.Join(root, workID, "old-org", "local_old.json"), `{"sessionId":"local_old","title":"Old"}`)
	put(t, filepath.Join(root, clientID, orgID, "local_unrelated.json"), `{"sessionId":"local_unrelated","title":"Unrelated"}`)
	put(t, filepath.Join(env.Install.DataDir, "config.json"), `{"lastKnownAccountUuid":"`+workID+`","sshTransportFlagLastAnswer":{"accountUuid":"`+workID+`","orgUuid":"`+orgID+`"}}`)
	a := newTestApp(t, env, 110, 35)
	if cmd := press(a, "m"); cmd != nil {
		t.Fatal("multiple source accounts must require a choice")
	}
	if a.dialog == nil || a.dialog.title != i18n.T("ui.import.source") {
		t.Fatal("source account question missing")
	}
	for i, label := range a.dialog.choices {
		if strings.HasPrefix(label, "personal") {
			a.dialog.cursor = i
		}
	}
	if cmd := press(a, "enter"); cmd != nil {
		t.Fatal("multiple destination lists must require a choice")
	}
	if a.dialog == nil || len(a.dialog.choices) != 2 || !strings.Contains(a.dialog.choices[0], i18n.T("ui.import.last_used")) {
		t.Fatal("cached destination should sort first and remain a choice")
	}
	cmd := press(a, "enter")
	if cmd == nil {
		t.Fatal("expected import plan")
	}
	a.Update(cmd())
	if a.dialog == nil || !strings.Contains(a.dialog.body, "personal") || !strings.Contains(a.dialog.body, orgID[:8]) {
		t.Fatal("confirmation must identify source and destination")
	}
	press(a, "y")
	a.Update(a.runner.try()())
	if _, err := os.Stat(filepath.Join(root, workID, orgID, "local_unrelated.json")); !os.IsNotExist(err) {
		t.Fatal("unselected account was imported")
	}
	if _, err := os.Stat(filepath.Join(root, workID, "old-org", "local_"+personID[:8]+"-0000-4000-8000-000000000000.json")); !os.IsNotExist(err) {
		t.Fatal("import wrote into unselected destination")
	}
}
