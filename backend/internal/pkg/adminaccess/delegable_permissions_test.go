package adminaccess

import "testing"

func TestAccountAdministrationIsNotOfferedToKeys(t *testing.T) {
	foundUsers := false
	for _, p := range DelegablePermissions() {
		if p.Scope == "account" || p.ID == "openai.tokens.refresh" {
			t.Errorf("unexpected permission %s", p.ID)
		}
		if p.ID == "users.read" {
			foundUsers = true
		}
	}
	if !foundUsers {
		t.Fatal("missing user management permissions")
	}
}
