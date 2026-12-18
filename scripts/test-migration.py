"""Exercise the standalone helper in isolation. Only validate and plan with real Go."""
import hashlib
import json
import platform
import tarfile
import os
import pathlib
import pty
import select
import subprocess
import sys
import tempfile
import time
import unittest

Path = pathlib.Path
helper, binary = [str(Path(p).resolve()) for p in sys.argv[1:]]
fixture = """#!/usr/bin/env python3
import json, os, sys
from pathlib import Path
role = Path(sys.argv[0]).name
cmd = sys.argv[1]
args = sys.argv[2:]
config = Path(os.environ["TUNLITE_HOME"]) / "config/config.json"
tunnels = json.loads(config.read_text())["tunnels"]
with open("calls", "a") as log:
    print(role, cmd, *args, file=log)
if role == "old":
    if cmd in ("--version", "version"):
        print("0.10.3")
    elif cmd == "export":
        print(json.dumps(dict(version=1, tunnels=tunnels)))
    elif cmd == "status":
        if Path("disabled").exists() and not os.getenv("STALE"):
            tunnels[0]["enabled"] = False
        print(json.dumps(dict(daemon=dict(running=True), tunnels=tunnels)))
    elif cmd == "disable":
        Path("disabled").touch()
    elif cmd == "enable":
        Path("disabled").unlink(missing_ok=True)
    else:
        sys.exit(2)
elif cmd in ("version", "validate") or "--dry-run" in args:
    os.execv(os.environ["BINARY"], [os.environ["BINARY"], cmd, *args])
elif cmd == "import":
    results = [dict(connection=t["name"], outcome="added") for t in tunnels]
    if os.getenv("PARTIAL"):
        results[-1]["outcome"] = "failed"
    print(json.dumps(dict(protocolVersion=1, outcome="applied", dryRun=False, conditions=[], results=results)))
elif cmd == "enable" and os.getenv("FAIL_ENABLE"):
    sys.exit(1)
elif cmd not in ("check", "enable", "disable", "status"):
    sys.exit(2)
"""


class Migration(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.env = dict(PATH=os.environ["PATH"], HOME=str(self.root),
                        TUNLITE_HOME=str(self.root), BINARY=binary, TERM="dumb")
        for role in ("old", "new"):
            cli = self.root / role
            cli.write_text(fixture)
            cli.chmod(0o700)
        self.cmd = ["node", helper, "--old", str(self.root / "old")]
        self.new = ["--new", str(self.root / "new")]
        self.config = self.root / "config/config.json"
        self.config.parent.mkdir()
        self.tunnel = dict(name="db", enabled=True, autoSetupKey=True, tags=["work"],
                           host="deploy@example.invalid", port=2222, jump=["jump.example.invalid"],
                           identityFile=None, sshOptions=[], forwards=[
                               dict(type="local", bind="127.0.0.1", srcPort=15432, destHost="localhost", destPort=5432),
                               dict(type="remote", bind="127.0.0.1", srcPort=18080, destHost="localhost", destPort=80),
                               dict(type="dynamic", bind="127.0.0.1", srcPort=11080)])
        self.save()

    def save(self):
        self.config.write_text(json.dumps(dict(version=1, tunnels=[self.tunnel], secret="local-only")))

    def invoke(self, args, success=True):
        result = subprocess.run(self.cmd + args, cwd=self.root, env=self.env,
                                stdin=subprocess.DEVNULL, capture_output=True, timeout=20)
        self.assertEqual(result.returncode == 0, success, result)

    def changes(self):
        return [line.split()[:2] for line in (self.root / "calls").read_text().splitlines()
                if line.split()[1] in ("disable", "enable", "import") and "--dry-run" not in line]

    def test_documented_command(self):
        guide = Path(__file__).resolve().parents[1] / "docs/UPGRADE.md"
        command, = set(line for line in guide.read_text().splitlines() if line.startswith("f=$(mktemp)"))
        suffix = "macos" if sys.platform == "darwin" else (
            "linux_arm64" if platform.machine() == "aarch64" else "linux_x64")
        archive = self.root / f"tunlite_1.0.0_{suffix}.tar.gz"
        with tarfile.open(archive, "w:gz") as tar:
            tar.add(binary, arcname="tunlite")
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        sums = self.root / "SHA256SUMS"
        sums.write_text(f"{digest}  {archive.name}\n")
        self.env.update(PATH=str(self.root) + os.pathsep + self.env["PATH"],
                        HELPER=helper, TMPDIR=str(self.root))
        old = self.root / "tunlite"
        old.write_text('#!/bin/sh\nexec "$HOME/old" "$@"\n')
        old.chmod(0o700)
        curl = self.root / "curl"
        curl.write_text("""#!/usr/bin/env python3
import os, shutil, sys
from pathlib import Path
url, = [a for a in sys.argv if a.startswith('https://')]
dest = sys.argv[sys.argv.index('-o') + 1]
if url == 'https://raw.githubusercontent.com/tunlite/tunlite/main/scripts/tunlite-migrate.js':
    shutil.copyfile(os.environ['HELPER'], dest)
else:
    assert url.startswith('https://github.com/tunlite/tunlite/releases/download/v1.0.0/')
    shutil.copyfile(Path(url).name, dest)
""")
        curl.chmod(0o700)
        self.cmd, self.new = ["sh", "-ec", command], []
        target = self.root / ".local/tunlite-v1/bin/tunlite"
        self.cmd[-1] = command + " --dry-run"
        self.invoke([])
        self.assertFalse(target.exists())
        self.cmd[-1] = command
        sums.write_text(f"{'0' * 64}  {archive.name}\n")
        self.interactive("", False)
        self.assertFalse(target.exists())
        sums.write_text(f"{digest}  {archive.name}\n")
        self.interactive("n", True)
        self.assertEqual(target.read_bytes(), Path(binary).read_bytes())
        self.assertFalse(self.changes())

    def test_export_and_preview(self):
        args = ["--export", "out.json"]
        self.invoke(args)
        out = self.root / "out.json"
        self.assertEqual(out.stat().st_mode & 0o777, 0o600)
        raw = out.read_text()
        item = json.loads(raw)["items"][0]
        self.assertEqual(item["metadata"]["group"], "work")
        self.assertEqual(item["spec"]["config"]["forwards"], self.tunnel["forwards"])
        for field in ("local-only", "enabled", "autoSetupKey"):
            self.assertNotIn(field, raw)
        self.invoke(args, False)
        self.assertEqual(out.read_text(), raw)
        self.invoke(["--new", binary, "--dry-run"])
        self.tunnel["sshOptions"] = ["SetEnv=TEST=unsafe"]
        self.save()
        self.invoke(["--new", binary, "--dry-run"], False)
        self.assertFalse(self.changes())

    def test_ambiguous_input(self):
        for fields in [dict(tags=["one", "two"]), dict(name="all")]:
            self.tunnel.update(tags=[], name="db")
            self.tunnel.update(fields)
            self.save()
            self.invoke(["--export", "out.json"], False)
            self.assertFalse((self.root / "out.json").exists())

    def interactive(self, answers, success):
        master, slave = pty.openpty()
        self.addCleanup(os.close, master)
        self.addCleanup(os.close, slave)
        with subprocess.Popen(self.cmd + self.new, cwd=self.root, env=self.env,
                              stdin=slave, stdout=slave, stderr=slave) as proc:
            data = b""
            deadline = time.monotonic() + 20
            try:
                while proc.poll() is None:
                    if time.monotonic() > deadline:
                        self.fail(data)
                    if select.select([master], [], [], 0.1)[0]:
                        data += os.read(master, 4096)
                        if b"[y/N]" in data and answers:
                            os.write(master, answers[0].encode() + b"\n")
                            answers = answers[1:]
                            data = b""
                self.assertEqual(proc.returncode == 0, success, data)
                self.assertFalse(answers, data)
            finally:
                if proc.poll() is None:
                    proc.kill()

    def test_accept(self):
        self.interactive("yyy", True)
        self.assertEqual(self.changes(), [["new", "import"], ["old", "disable"], ["new", "enable"]])
        backup, = self.root.glob(".tunlite-migration-*/config.json")
        self.assertEqual(backup.read_bytes(), self.config.read_bytes())

    def test_incomplete_results(self):
        self.env["PARTIAL"] = "1"
        self.interactive("y", False)
        self.assertEqual(self.changes(), [["new", "import"]])

    def test_skip(self):
        self.interactive("yn", True)
        self.assertEqual(self.changes(), [["new", "import"]])

    def test_disabled(self):
        self.tunnel["enabled"] = False
        self.save()
        self.interactive("y", True)
        self.assertEqual(self.changes(), [["new", "import"]])

    def test_stale_daemon(self):
        self.env["STALE"] = "1"
        self.interactive("yy", False)
        self.assertEqual(self.changes(), [["new", "import"], ["old", "disable"], ["old", "enable"]])

    def test_rollback(self):
        for fail in (False, True):
            (self.root / "calls").write_text("")
            if fail:
                self.env["FAIL_ENABLE"] = "1"
            self.interactive("yy" if fail else "yyn", False)
            self.assertEqual(self.changes(), [["new", "import"], ["old", "disable"],
                                              ["new", "enable"], ["new", "disable"], ["old", "enable"]])


if __name__ == "__main__":
    unittest.main(argv=sys.argv[:1])
