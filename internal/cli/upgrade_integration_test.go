package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/tunlite/tunlite/internal/service"
)

// TestReleaseBinaryUpgradeKeepsNativeSSH verifies a real user service across
// replacement and removal of the executable that initially created it.
func TestReleaseBinaryUpgradeKeepsNativeSSH(t *testing.T) {
	previous, candidate := os.Getenv("TUNLITE_PREVIOUS_BINARY"), os.Getenv("TUNLITE_RELEASE_BINARY")
	if os.Getenv("TUNLITE_REAL_UPGRADE_E2E") != "1" {
		t.Skip("set TUNLITE_REAL_UPGRADE_E2E=1, TUNLITE_PREVIOUS_BINARY and TUNLITE_RELEASE_BINARY")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Fatalf("native upgrade E2E requires macOS or Linux, got %s", runtime.GOOS)
	}
	if !filepath.IsAbs(previous) || !filepath.IsAbs(candidate) {
		t.Fatal("TUNLITE_PREVIOUS_BINARY and TUNLITE_RELEASE_BINARY must both be absolute paths")
	}
	root := t.TempDir()
	t.Setenv("TUNLITE_HOME", filepath.Join(root, "tunlite-home"))
	installed := filepath.Join(root, "tunlite")
	install := func(binary string) {
		t.Helper()
		raw, err := os.ReadFile(binary)
		if err != nil {
			t.Fatal(err)
		}
		staged := installed + ".new"
		if err := os.WriteFile(staged, raw, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(staged, installed); err != nil {
			t.Fatal(err)
		}
	}
	version := func(binary string) string {
		t.Helper()
		var out struct {
			Version string `json:"version"`
		}
		raw := invokeReleaseBinary(t, binary, "version", "--json")
		if err := json.Unmarshal([]byte(raw), &out); err != nil || out.Version == "" {
			t.Fatalf("invalid version output from %s: %s", binary, raw)
		}
		return out.Version
	}
	install(previous)
	oldVersion, newVersion := version(installed), version(candidate)
	if oldVersion == newVersion {
		t.Fatalf("expected two different release versions, got %s", oldVersion)
	}

	sshPath, err := exec.LookPath("ssh")
	if err != nil {
		t.Fatal(err)
	}
	server := startRealSSHD(t)
	t.Setenv("TUNLITE_SSH", createPinnedHostSSHWrapper(t, sshPath, server.knownHostsFile))
	name := fmt.Sprintf("it-upgrade-%d-%d", os.Getpid(), time.Now().UnixNano())
	t.Logf("isolated native service %s: %s -> %s", name, oldVersion, newVersion)
	assertReleaseServiceNameAvailable(t, name)
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, name)
	}))
	t.Cleanup(target.Close)
	port := reserveTCPPort(t)
	address := fmt.Sprintf("127.0.0.1:%d", port)
	if runtime.GOOS == "linux" {
		adapter, err := service.NewCurrent(nil)
		if err != nil {
			t.Fatal(err)
		}
		path := adapter.Target(name).Path
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("cannot establish that test unit %s is unused: %v", path, err)
		}
		t.Cleanup(func() {
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Errorf("unit %s not confirmed absent after cleanup: %v", path, err)
			}
		})
	}
	removed := false
	observed := map[int]struct{}{}
	t.Cleanup(func() {
		if !removed {
			// An incompatible candidate may fail to read the original record.
			for _, binary := range []string{candidate, previous} {
				for _, action := range []string{"stop", "remove"} {
					bestEffortReleaseCommand(binary, action, name, "--json", "--non-interactive")
				}
			}
		}
		cleanupReleaseService(t, candidate, name, true, observed)
	})
	invokeReleaseBinary(t, installed, "add", name, "-p", strconv.Itoa(server.port), "-i", server.clientKey,
		"-L", fmt.Sprintf("127.0.0.1:%d:127.0.0.1:%d", port, target.Listener.Addr().(*net.TCPAddr).Port),
		server.username+"@127.0.0.1", "--json", "--non-interactive")
	invokeReleaseBinary(t, installed, "start", name, "--json", "--non-interactive")
	before := waitForReleaseServiceHealthy(t, installed, name, 0, 15*time.Second)
	assertReleaseServiceState(t, before, service.ModeBackground, service.ProcessRunning)
	pid := releaseServicePID(t, before)
	observed[pid] = struct{}{}
	assertReleaseSSHProcess(t, pid, server.clientKey)
	// Keep a single socket across both actions. A retrying HTTP client could
	// mask a broken established stream by dialing a new connection.
	dial := func() net.Conn {
		t.Helper()
		c, err := net.DialTimeout("tcp", address, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	request := func(c net.Conn, r *bufio.Reader) {
		t.Helper()
		if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\n\r\n", address); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(r, nil)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK || string(body) != name || resp.Close {
			t.Fatalf("unexpected forwarded response status=%d close=%t body=%q err=%v", resp.StatusCode, resp.Close, body, err)
		}
	}
	stream := dial()
	defer stream.Close()
	reader := bufio.NewReader(stream)
	traffic := func() {
		t.Helper()
		request(stream, reader)
		fresh := dial()
		defer fresh.Close()
		request(fresh, bufio.NewReader(fresh))
	}
	traffic()

	check := func(phase, binary string) {
		t.Helper()
		// Verify traffic before any status command could interact with the service.
		traffic()
		state := releaseServiceState(t, binary, name)
		assertReleaseServiceState(t, state, service.ModeBackground, service.ProcessRunning)
		current := releaseServicePID(t, state)
		observed[current] = struct{}{}
		if current != pid {
			t.Fatalf("%s changed provider PID from %d to %d", phase, pid, current)
		}
		assertReleaseSSHProcess(t, current, server.clientKey)
		t.Logf("%s: established and fresh HTTP streams forwarded, original SSH PID %d", phase, pid)
	}
	install(candidate)
	if got := version(installed); got != newVersion {
		t.Fatalf("replacement version %s, want %s", got, newVersion)
	}
	check("replacement", installed)
	if err := os.Remove(installed); err != nil {
		t.Fatal(err)
	}
	check("removal", candidate)
	invokeReleaseBinary(t, candidate, "stop", name, "--json", "--non-interactive")
	assertReleaseServiceState(t, releaseServiceState(t, candidate, name), service.ModeStopped, service.ProcessInactive)
	invokeReleaseBinary(t, candidate, "remove", name, "--json", "--non-interactive")
	removed = true
}
