package security

import "testing"

func TestHasAuthorityMatchesWholeEntriesOnly(t *testing.T) {
	cases := []struct {
		authorities string
		authority   string
		want        bool
	}{
		{"organization:1:read", "organization:1:read", true},
		{"system:root:admin,organization:1:read", "organization:1:read", true},
		{"organization:1:read, organization:2:write", "organization:2:write", true},
		{"organization:1:readonly", "organization:1:read", false},
		{"xorganization:1:read", "organization:1:read", false},
		{"organization:11:read", "organization:1:read", false},
		{"", "organization:1:read", false},
	}
	for _, c := range cases {
		if got := hasAuthority(c.authorities, c.authority); got != c.want {
			t.Errorf("hasAuthority(%q, %q) = %v, want %v", c.authorities, c.authority, got, c.want)
		}
	}
}

func TestReadRoleDoesNotCrossCatalogs(t *testing.T) {
	authorities := "organization:111:admin,organization:222:read"
	if hasOrganizationReadRole(authorities, "111:admin,organization:222") {
		t.Error("catalog id must match a whole authority entry")
	}
	if !hasOrganizationReadRole(authorities, "222") {
		t.Error("read authority must grant read")
	}
	if hasOrganizationWriteRole(authorities, "222") {
		t.Error("read authority must not grant write")
	}
}
