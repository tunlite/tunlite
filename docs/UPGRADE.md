# Upgrading Tunlite · 升级指南

[中文](#从-0103-迁移到-go-版)

## From Node 0.10.3 to Go v1

Plan a short interruption per tunnel. Keep a separate way to reach the machine if you are
using the tunnel you plan to change. Windows users should stay on 0.x for now.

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
