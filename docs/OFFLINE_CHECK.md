# Tunlite 1.0 真机离线验收

这是未发布的本地演练包，版本号用于校验打包流程。请勿公开分发。
在目标机的普通账号下执行，建议使用独立测试账号。保留结果文件，失败时保留终端报错。
不需要 Go 或外网，运行过程无需提供远端主机或密钥。

## 准备环境

- Apple Silicon Mac 请在图形登录后的原生终端运行，`uname -m` 应显示 arm64。
  系统需可用 ssh、sshd、ssh-keygen 和 lipo。可先执行 `xcrun --find lipo`。
- Linux 请在 x64 或 arm64 真机的普通用户登录会话中运行。需要 systemd 用户服务、
  可读的用户日志、OpenSSH 客户端和服务端程序、ps、tar、sha256sum。可先检查
  `systemctl --user status` 和 `journalctl --user -n 1`。无须向公网开放 sshd。
- 建议在用户主目录下新建空目录（避开 macOS 下载、桌面、文稿等受保护目录），下载压缩包与配套校验文件，按平台核对摘要。请与交付消息中的 SHA-256 比对。
  解压到可执行且有写权限的本地目录，临时目录也需要允许执行程序。

```sh
# macOS
shasum -a 256 -c tunlite-check.tar.gz.sha256
# Linux 用这一条
sha256sum -c tunlite-check.tar.gz.sha256
```

## 用户服务验收

校验通过后执行以下命令。

```sh
tar -xzf tunlite-check.tar.gz
cd tunlite-check
sh scripts/test-offline.sh
```

脚本按本机架构选取预编译工具，验证发行包、版本和 Skill，启动仅监听回环的临时
OpenSSH 服务与 HTTP 目标。它会创建测试用用户服务，验证三种转发、启动、停止、手动重启、日志、
自动恢复和清理，故障注入仅终止测试进程。无需替换现有 CLI 或重启机器。
请等待脚本退出，避免强制中断。失败后先检查终端输出和残留测试服务，勿批量删除服务。

### 跨版本补测

在同一账号下准备已验证校验和与构建证明的上一公开 Go 版可执行文件，使用绝对路径。
Linux 先执行 `journalctl --user -n 0 --no-pager`，确认当前用户可以读取日志。
若读取失败，请换用具备用户日志访问权限的普通验收账号。不要以 root 运行整套验收。

```sh
TUNLITE_PREVIOUS_BINARY=/absolute/path/to/previous/tunlite sh scripts/test-offline.sh
```

脚本只替换和删除临时副本。确认报告包含 `TestReleaseBinaryUpgradeKeepsNativeSSH=PASS`。
未指定历史程序时只执行常规验收，不能将其计作跨版本通过。历史程序由验收者单独准备，
不随离线包分发。另行记录其版本和归档摘要。

## 仅 macOS 的管理员验收

用户验收通过后，在同一目录下用具备管理员权限的普通账号运行，需要 Python 3。
该步骤会创建并清理测试 LaunchDaemon，执行用户与系统服务迁移、真实流量及失败检查。
会清除当前 sudo 授权缓存并临时登记本机测试主机指纹到 ~/.ssh/known_hosts，
结束时将本次临时条目注释停用，会留下该行注释。运行时请避免并发修改此文件。保留交互终端，按 sudo 提示在本机
完成授权。不要给整个脚本加 sudo，不要用管道或重定向。

```sh
sh scripts/test-offline.sh system
```

## 回传

发送包目录的 `offline-*.txt` 以及系统版本和机器类型。失败时补充已脱敏的报错，
不要发送私钥、密码或完整 SSH 配置。保留失败现场直至确认清理完成。
本脚本没有模拟真实硬件重启、长期网络波动或真实用户持续使用。

维护者可在 macOS 源码根目录运行
`scripts/package-offline.sh <已验证的稳定版演练产物目录> <新的输出目录>` 重新制包。
