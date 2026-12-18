# Upgrading Tunlite · 升级指南

[中文](#从-0103-迁移到-go-版)

## From Node 0.10.3 to Go v1

Plan a short interruption per tunnel. Keep a separate way to reach the machine if you are
using the tunnel you plan to change. Windows users should stay on 0.x for now.

### Guided migration on macOS and Linux

Keep 0.10.3 on PATH with Node 18+. Its `update` command cannot install Go v1.
Once v1.0.0 is published, run this in an interactive terminal:

```sh
f=$(mktemp) && curl -qfsSL --proto '=https' https://raw.githubusercontent.com/tunlite/tunlite/main/scripts/tunlite-migrate.js -o "$f" && node "$f"
```

The [standalone script](../scripts/tunlite-migrate.js) downloads the v1.0.0
archive for your platform and checks it against the release SHA-256 before
installing alongside the old CLI at `~/.local/tunlite-v1/bin/tunlite`.
Declining import leaves that binary in place. Keep this path for the services. Append `--dry-run` to preview without installing,
or `--export connections.json` to export privately without downloading v1.
Validate the export with `tunlite validate connections.json` on the v1 machine.
Use `--old /path/to/old/tunlite` to select 0.10.3 or `--new /path/to/new/tunlite`
to use an existing verified binary offline. To inspect the script first, stop
before `&& node "$f"`. The command runs code from the main branch.

Custom `--config FILE` paths are for export and preview. A single tag maps
to a group. Resolve multiple tags in a private copy before exporting.
Check SSH options, identity paths and aliases manually. V1 ignores
`~/.ssh/config`. Webhooks, automatic key setup and enabled state stay out of the export.

Keep both configurations unchanged in other sessions during migration.
Interactive mode saves a private backup under `~/.tunlite-migration-*` and
asks before importing stopped declarations. For each enabled connection it
offers to check authentication, disable the old tunnel and enable v1 autostart.
Verify real traffic before answering yes. A failed switch or rejected traffic
check triggers a rollback attempt for that tunnel. Verify recovery yourself.
After interruption, partial import or a skipped switch, inspect both versions.
Finish existing declarations manually, skipping add. Never force a reimport.
Retire the old daemon and adjust PATH only after verifying all connections
and login recovery. See manual steps and rollback below.

### Manual migration

1. Before installing over anything, run `type -a tunlite` and `tunlite --version`.
   Keep the old runtime and install the verified [v1 binary](INSTALL_AND_ACCEPTANCE.md)
   at a separate path. The examples below assume two existing absolute paths.
2. Record which connections were enabled. Back up the actual 0.x config, including
   local settings. The export contains only tunnels. Keep both private.
3. Recreate each declaration separately. V1 accepts only its own ConnectionList format.
   Supply the actual SSH host, user, port, jump hosts and identity. SSH aliases and
   implicit options from ~/.ssh/config are ignored. Verify the host key independently
   before first use. Replace the example host and ports throughout.

```sh
old=/absolute/path/to/old/tunlite
new=/absolute/path/to/new/tunlite
backup=$(mktemp -d)
echo "$backup"
"$old" list > "$backup/list.txt"
"$old" export > "$backup/tunnels.json"
# Adjust for a custom --config or TUNLITE_HOME/config/config.json.
cp "${XDG_CONFIG_HOME:-$HOME/.config}/tunlite/config.json" "$backup/config.json"
"$new" version
"$new" add db -L 5432:localhost:5432 deploy@app01 --dry-run
```

Check the backup and preview before proceeding. Save the backup in a private, durable
directory. For a previously enabled connection, switch one listener at a time.

```sh
"$old" disable db
"$new" add db -L 5432:localhost:5432 deploy@app01
"$new" check db
"$new" enable db
"$new" status db
```

Run commands individually and stop on errors. For a disabled tunnel, only add the
declaration. Test real traffic through the tunnel, including from the remote end for
`-R`. Check login recovery before retiring the old service with
`"$old" uninstall service` if previously installed. Avoid `--purge` since both
versions can share a directory. Confirm the active CLI with `type -a tunlite` and
`tunlite version`. Old webhooks, tags and autostart settings do not migrate automatically.

**Rollback.** Stop the new persistent connection with `"$new" disable db`
(or `stop db` for a temporary background connection). Confirm its ports are free.
If you removed the old autostart service, restore it with `"$old" install service`.
Run `"$old" enable db` only for formerly enabled tunnels and verify traffic.
Leave the stopped v1 declaration in place for retry. If you retry, skip the duplicate add.

## Updating an existing Go v1 installation

Keep the old binary. Save `tunlite export --output connections-backup.json` in a private
directory and record `tunlite status --json` separately. Export excludes machine-local
service state and scope. Upgrade via the original channel, then verify the selected
binary, status and real traffic. For a compatible rollback, restore the previous binary.
If the configuration version is incompatible, return to the compatible newer CLI before
editing any files. Do not import over live services to resolve a version mismatch.

## 从 0.10.3 迁移到 Go 版

每条连接会短暂中断。操作前准备独立的远程登录通道。Windows 暂留在旧版。

### 使用迁移脚本

保留 PATH 中的 0.10.3 和 Node.js 18+。旧版 `update` 无法安装 Go 版。
v1.0.0 发布后，在交互终端执行这一条命令。

```sh
f=$(mktemp) && curl -qfsSL --proto '=https' https://raw.githubusercontent.com/tunlite/tunlite/main/scripts/tunlite-migrate.js -o "$f" && node "$f"
```

命令从 main 分支下载并执行[独立脚本](../scripts/tunlite-migrate.js)。要先检查脚本，
请暂时省略末尾的 `&& node "$f"`。脚本自动下载对应平台的 v1.0.0，核对 SHA-256，
将新版放在 `~/.local/tunlite-v1/bin/tunlite`，保留旧版。取消导入后也会保留新版二进制，服务依赖此路径。

在命令末尾加 `--dry-run` 可只预演，不安装。加 `--export connections.json` 可只导出，
无需下载新版。请私密保存，在目标机用新版 `tunlite validate connections.json` 校验。
可用 `--old /旧版绝对路径/tunlite` 指定旧版，或用 `--new /新版绝对路径/tunlite` 离线使用已校验的新版。
自定义 `--config 文件` 仅用于导出或预演。
单标签转为分组，多标签请在私有配置副本中选一个再导出。核对 SSH 别名、选项和密钥路径。
导出不含 Webhook、自动配钥和启用状态。

迁移期间请勿在其他会话中修改两边的配置。交互迁移会在 `~/.tunlite-migration-*` 私密备份原配置和转换结果，经确认后导入停止的连接。
对原已启用的连接逐条确认，检查认证、停旧、开启新版自启。请用实际流量验证后再回答 y。
切换失败或流量验证未通过时，脚本会尝试恢复当前连接，请自行核实恢复情况。
若中断、部分导入或跳过切换，请检查两边状态，按下方步骤手动完成，已有声明跳过 add，
不要强制覆盖。确认全部连接和重新登录恢复正常后，再处理旧服务和 PATH。

### 手动迁移

1. 用 `type -a tunlite` 和 `tunlite --version` 确认旧版路径。保留旧运行时，将
   [已校验的 Go 二进制](INSTALL_AND_ACCEPTANCE.md) 放在独立路径。上方第一组命令中的
   old、new 分别换成两个绝对路径。记录原启用状态，确认导出和完整配置备份可读，
   把临时备份转存至私有持久目录。自定义配置请按实际路径备份。
2. 旧导出仅含隧道，不能直接导入 v1。按上方示例逐条预演。请写明真实地址、账号、
   端口、跳板和密钥，v1 忽略 SSH Config 别名。首次使用前独立核对主机指纹。
3. 按第二组命令逐步切换，出错即停。先停旧连接，再创建新声明、检查认证、启用并
   查看状态。原先未启用的连接只执行 add。用真实请求验证业务，反向转发从远端验证。
4. 验证重新登录后能恢复，再用旧版 `uninstall service` 移除原有自启服务。
   两代配置可能共用目录，请勿使用 `--purge`。核对 PATH 和版本。
   Webhook、标签和自启设置需单独处理。

**回退**时先用新版 disable 停止长期连接，临时后台连接用 stop。确认端口已释放。
若已移除旧自启服务，用旧版 install service 恢复。仅对原先启用的连接执行旧版
enable，再验证真实流量。新版声明可以保持停止，重试时跳过 add。

**已有 Go 版升级**时保留原二进制，在私有目录用 `tunlite export --output connections-backup.json`
备份声明，另存 `tunlite status --json` 记录本机范围和运行状态。沿原渠道更新，核对路径、
版本、状态和真实流量。配置兼容时可换回原二进制。若旧版无法读取新配置，先恢复能读取配置的
新版，避免直接覆盖正在运行的连接。
