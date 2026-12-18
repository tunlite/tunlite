package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunlite/tunlite/internal/plan"
	"github.com/tunlite/tunlite/internal/service"
)

func TestHumanStatusAndStartExplainSSHProbeCoverage(t *testing.T) {
	local := plan.Endpoint{Direction: "access", Protocol: "tcp"}
	remote := plan.Endpoint{Direction: "publish", Protocol: "tcp"}
	for _, tc := range []struct {
		name      string
		endpoints []plan.Endpoint
		health    string
		want      string
	}{
		{"local or SOCKS", []plan.Endpoint{local}, service.HealthHealthy, "local TCP reachable · target unverified"},
		{"remote", []plan.Endpoint{remote}, service.HealthUnknown, "remote listener unverified · target unverified"},
		{"mixed", []plan.Endpoint{local, remote}, service.HealthHealthy, "local TCP reachable · remote listener unverified · target unverified"},
		{"failed probe", []plan.Endpoint{local}, service.HealthUnhealthy, "local TCP probe failed · target unverified"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := fixtureStatusRow(t)
			row.state.Endpoints, row.state.Health = tc.endpoints, tc.health
			detail := strings.Join(renderStatusDetail(row, false, languageEnglish), "\n")
			if !strings.Contains(detail, tc.want) {
				t.Fatalf("missing %q in %s", tc.want, detail)
			}
			var out bytes.Buffer
			result := serviceItemResult{State: &row.state, Connection: "db", Outcome: "applied"}
			if err := renderServiceResults(IO{Out: &out}, options{Language: languageEnglish}, "enable", []serviceItemResult{result}); err != nil || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("err=%v out=%s", err, out.String())
			}
		})
	}
}

func TestPendingStartNeverClaimsConnectivity(t *testing.T) {
	row := fixtureStatusRow(t)
	row.state.Endpoints = []plan.Endpoint{{Direction: "access"}}
	result := serviceItemResult{State: &row.state, Connection: "db", Outcome: "starting"}
	var out bytes.Buffer
	if err := renderServiceResults(IO{Out: &out}, options{Language: languageChinese}, "restart", []serviceItemResult{result}); err != nil || !strings.Contains(out.String(), "重启中") || !strings.Contains(out.String(), "tunlite status db") || strings.Contains(out.String(), "可达") {
		t.Fatalf("err=%v out=%s", err, out.String())
	}
}

func TestHumanCheckExplainsAuthenticationOnly(t *testing.T) {
	t.Setenv("TUNLITE_HOME", t.TempDir())
	setTestSSH(t)
	for lang, want := range map[string]string{"zh-CN": "仅检查了 SSH 认证", "en": "Only SSH authentication"} {
		code, out, stderr := invoke(t, "check", "me@example.com", "--lang", lang)
		if code != 0 || stderr != "" || !strings.Contains(out, want) {
			t.Fatalf("exit=%d stdout=%s stderr=%s", code, out, stderr)
		}
	}
}
