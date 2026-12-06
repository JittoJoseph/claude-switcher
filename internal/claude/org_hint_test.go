package claude

import (
	"path/filepath"
	"testing"
)

func TestLastUsedOrgRequiresMatchingAccount(t *testing.T) {
	for _, tc := range []struct{ name, data, want string }{
		{"scoped", `{"lastKnownAccountUuid":"a","sshTransportFlagLastAnswer":{"accountUuid":"a","orgUuid":"o"}}`, "o"},
		{"foreign hint", `{"lastKnownAccountUuid":"a","sshTransportFlagLastAnswer":{"accountUuid":"b","orgUuid":"o"}}`, ""},
		{"foreign login", `{"lastKnownAccountUuid":"b","sshTransportFlagLastAnswer":{"accountUuid":"a","orgUuid":"o"}}`, ""},
		{"missing", `{}`, ""},
		{"invalid", `{`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, "config.json"), tc.data)
			if got := LastUsedOrg(dir, "a"); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
