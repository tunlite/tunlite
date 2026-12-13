package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestQuickStartAndSSHConfigGuidance(t *testing.T) {
	t.Setenv("TUNLITE_LANG", "")
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--help"}, "快速开始"},
		{[]string{"-h", "--lang", "en"}, "Quick start"},
		{[]string{"help"}, "unmanage"},
		{[]string{"help", "check"}, "~/.ssh/config"},
		{[]string{"add", "--help", "--lang", "en"}, "~/.ssh/config"},
	} {
		code, out, stderr := invoke(t, tc.args...)
		if code != 0 || stderr != "" || !strings.Contains(out, tc.want) {
			t.Errorf("%v exit=%d stdout=%q stderr=%q", tc.args, code, out, stderr)
		}
		if strings.HasPrefix(tc.args[0], "-") && (!strings.Contains(out, "tunlite enable db") || strings.Contains(out, "unmanage")) {
			t.Errorf("expected concise help, got %s", out)
		}
	}
}

func TestGuidanceRespectsDryRunAndRuntimeMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	t.Setenv("TUNLITE_LANG", "zh-CN")
	setTestSSH(t)
	run := useFakeServiceAdapter(t, newFakeServiceAdapter(filepath.Join(home, "native")))
	for _, tc := range []struct {
		args []string
		want string
		exit int
	}{
		{[]string{"add", "db", "-D", "1080", "me@example.com", "--dry-run"}, "将添加", 0},
		{[]string{"add", "db", "-D", "1080", "me@example.com", "--dry-run", "--lang", "en"}, "Would add", 0},
		{[]string{"add", "db", "-D", "1080", "me@example.com"}, "tunlite enable db", 0},
		{[]string{"restart", "db"}, "tunlite start db", 1},
		{[]string{"start", "db"}, "", 0},
		{[]string{"disable", "db"}, "tunlite stop db", 1},
		{[]string{"enable", "db"}, "", 0},
		{[]string{"stop", "db"}, "tunlite disable db", 1},
		{[]string{"start", "db", "--lang", "en"}, "tunlite status db", 1},
	} {
		code, out, stderr := run(t, tc.args...)
		if code != tc.exit || !strings.Contains(out+stderr, tc.want) || (strings.Contains(out, "将添加") && strings.Contains(out, "tunlite enable")) {
			t.Fatalf("%v exit=%d stdout=%q stderr=%q", tc.args, code, out, stderr)
		}
	}
}

func TestDisabledSystemLifecycleGuidance(t *testing.T) {
	home := t.TempDir()
	t.Setenv("TUNLITE_HOME", home)
	setTestSSH(t)
	run := useFakeServiceAdapter(t, &scopedFakeServiceAdapter{fakeServiceAdapter: newFakeServiceAdapter(filepath.Join(home, "native"))})
	for _, args := range [][]string{
		{"add", "db", "-R", "1080:localhost:1080", "me@example.com"},
		{"enable", "db", "--scope", "system"},
		{"disable", "db"},
	} {
		if code, out, stderr := run(t, args...); code != 0 {
			t.Fatalf("%v exit=%d stdout=%s stderr=%s", args, code, out, stderr)
		}
	}
	for _, command := range []string{"stop", "start", "restart"} {
		for _, lang := range []string{"zh-CN", "en"} {
			code, _, msg := run(t, command, "db", "--lang", lang)
			if code != 1 || !strings.Contains(msg, "tunlite enable db") || (command != "restart" && !strings.Contains(msg, "tunlite disable db")) ||
				strings.Contains(msg, "tunlite start db") || strings.Contains(msg, "已开启自动启动") || strings.Contains(msg, "Autostart is enabled") {
				t.Errorf("%s %s exit=%d stderr=%s", command, lang, code, msg)
			}
		}
	}
}
