package s2s

import (
	"testing"
)

const testSecret = "test-secret-open-api"

func TestIssueVerifyToken(t *testing.T) {
	cases := []struct {
		name     string
		args     IssueArgs
		wantSub  string
		wantStyp string
		wantScp  []string
	}{
		{
			name: "digital partner",
			args: IssueArgs{
				Secret: testSecret, Issuer: "open", ClientID: "dig_abc",
				SubjectType: SubjectTypeDigital, SubjectID: "digital-uuid-001",
				Audience: AudienceOpen, Scopes: []string{"digital:send", "digital:group"},
			},
			wantSub: "digital-uuid-001", wantStyp: SubjectTypeDigital,
			wantScp: []string{"digital:send", "digital:group"},
		},
		{
			name: "service account",
			args: IssueArgs{
				Secret: testSecret, Issuer: "open", ClientID: "beaver-server",
				SubjectType: SubjectTypeService, SubjectID: "beaver-server",
				Audience: AudienceOpen,
			},
			wantSub: "beaver-server", wantStyp: SubjectTypeService,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := IssueToken(tc.args)
			if err != nil {
				t.Fatalf("IssueToken: %v", err)
			}
			got, err := VerifyToken(testSecret, AudienceOpen, raw)
			if err != nil {
				t.Fatalf("VerifyToken: %v", err)
			}
			if got.SubjectID != tc.wantSub || got.SubjectType != tc.wantStyp {
				t.Fatalf("sub/styp = %s/%s, want %s/%s", got.SubjectID, got.SubjectType, tc.wantSub, tc.wantStyp)
			}
			if len(got.Scopes) != len(tc.wantScp) {
				t.Fatalf("scopes = %v, want %v", got.Scopes, tc.wantScp)
			}
			for i := range tc.wantScp {
				if got.Scopes[i] != tc.wantScp[i] {
					t.Fatalf("scopes = %v, want %v", got.Scopes, tc.wantScp)
				}
			}
			if got.ClientID != tc.args.ClientID || got.Issuer != "open" {
				t.Fatalf("cid/iss = %s/%s", got.ClientID, got.Issuer)
			}
		})
	}
}

func TestVerifyTokenRejects(t *testing.T) {
	raw, err := IssueToken(IssueArgs{
		Secret: testSecret, Issuer: "open", ClientID: "dig_abc",
		SubjectType: SubjectTypeDigital, SubjectID: "digital-uuid-001",
		Audience: AudienceOpen,
	})
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}

	bad := []struct {
		name   string
		secret string
		aud    string
		raw    string
	}{
		{"wrong secret", "other-secret", AudienceOpen, raw},
		{"wrong audience", testSecret, "core:api", raw},
		{"garbage", testSecret, AudienceOpen, "not-a-jwt"},
		{"empty secret", "", AudienceOpen, raw},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := VerifyToken(tc.secret, tc.aud, tc.raw); err == nil {
				t.Fatal("expected reject, got nil error")
			}
		})
	}
}

func TestIssueTokenRequiresSubject(t *testing.T) {
	if _, err := IssueToken(IssueArgs{Secret: testSecret, ClientID: "x"}); err == nil {
		t.Fatal("expected reject when sub missing")
	}
	if _, err := IssueToken(IssueArgs{SubjectID: "y"}); err == nil {
		t.Fatal("expected reject when secret missing")
	}
}

func TestAuthenticateClientFailClosed(t *testing.T) {
	clients := map[string]ClientEntry{
		"beaver-server": {ClientID: "beaver-server", ClientSecret: "s1", Enabled: true, Scopes: []string{"a"}},
		"disabled":      {ClientID: "disabled", ClientSecret: "s2", Enabled: false},
	}
	if scopes, ok := AuthenticateClient(clients, "beaver-server", "s1"); !ok || len(scopes) != 1 {
		t.Fatalf("valid client rejected: ok=%v scopes=%v", ok, scopes)
	}
	for _, tc := range [][2]string{
		{"beaver-server", "wrong"}, {"disabled", "s2"}, {"", ""}, {"nope", "x"},
	} {
		if _, ok := AuthenticateClient(clients, tc[0], tc[1]); ok {
			t.Fatalf("invalid client accepted: %v", tc)
		}
	}
}
