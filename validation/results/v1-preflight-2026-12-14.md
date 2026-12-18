# Tunlite v1 发布前验证记录 · 2026-12-14

基线为公开 main 962411d。代码、脚本和文档位于本地 prep/v1-stable 的 f22360f。
本地构建只供验收，未签发在线构建证明，未创建 Tag 或上传发布产物。

## 已验证

- Go 1.26.6 中文测试、竞态检测、vet、模块校验和 tidy 差异检查通过，Go 1.25.14 英文测试通过。
  staticcheck 通过。govulncheck 未发现调用已知漏洞符号的路径，仍报告依赖模块存在公告。
- 预览版和稳定版两套演练包均生成 macOS Universal 2 及 Linux x64、arm64 归档。
  已验证校验清单、归档内容、匹配 Skill、Mac 临时目录安装和版本号。
- 本地 preview.1 与 preview.2 样本的 connection schema、add 预演 JSON 一致，
  capabilities 仅版本不同。该抽查无法替代多个公开预览及真实使用反馈。
- 最终离线包在 Intel macOS 用户会话和 Ubuntu 24.04 x64 虚拟机普通账号通过。
  逐项检查原生服务日志、进程恢复、实际归档 CLI、三类 SSH 转发流量、
  停止后重新启动、开启自动启动、故障恢复、手动重启、禁用和移除。
- Linux 虚拟机使用普通 UID 2000 账号、systemd 用户总线和可读的持久化用户日志。
  初始 VM 账号无法读取用户日志，换用上述独立测试账号复核。
- 修复 launchd 资源组字段覆盖进程状态。最终包在并行执行其他检查时曾有一次
  进程已启动但 TCP 探测等待超时。相同包单独连续两次通过，超时原因未确定。

## 12 月 14 日待验证项

[12 月 18 日更新](v1-m6-2026-12-18.md)已确认 Apple M6 用户级和管理员级通过。

- 按 [离线验收说明](../../docs/OFFLINE_CHECK.md) 收集 Apple Silicon user/system 与非容器 Linux 真机报告。
  本轮未实跑管理员 LaunchDaemon，已验证清理退出逻辑。需要记录系统版本与硬件架构。
- Docker Hub 不可达，备用镜像下载过慢，在 VM 重启前中断。本轮尚未完成
  scripts/test-linux-docker-e2e.sh 独立门禁。虚拟机结果单独记录。
- 继续核对启动超时、实际安装成功率、首次连接耗时、断线重连、多隧道使用及登录恢复。
  按 [版本规则](../../docs/VERSIONING.md) 完成公开预览反馈、兼容性和人工审查。
  当前默认安装渠道仍指向已公开版本。Tag、在线 CI、构建证明和正式发布需后续执行。

## Ubuntu 虚拟机重启补充验证

移走 CLI 后本地转发仍可访问。停止并启动虚拟机后，核对 boot_id 已更换，在未恢复 CLI
的情况下 HTTP 请求成功。恢复 CLI 后 unmanage 和 manage 保持相同 PID。注入服务定义
漂移后，resolve 预演和实际修复成功，配置恢复一致。紧接修复的第一次 HTTP 请求被拒绝，
稍后复查已恢复 persistent、监听正常且 HTTP 请求通过。已禁用并移除测试服务。

本次离线包 SHA-256 为
`cfe667f0c2f7270005af28320ad5bef6ff78add9de41cd16d378fb1f945cba10`。

## Apple M6 首轮反馈与离线包 r2

Mac18,5（macOS 27.2 / 26B123，原生 arm64）首轮用户级退出 1，停在 verify。
原包摘要和三个平台的归档摘要均通过。机器上的 lipo 拒绝同时验证两个架构，
单独验证 x86_64 和 arm64 均通过。未进入流量和管理员测试，本轮不计为真机通过。

r2 仅更新 scripts/verify-release.sh，逐个架构验证，任一步失败即退出。
新旧包解压后检查了全部 18 个文件的摘要和权限，只有该脚本内容不同。
Intel Mac 的 r2 离线用户级测试通过，M6 随后于 12 月 18 日完成复测并通过。

r2 SHA-256 为
`b899dc43d87867de04870da46aadea737d85af38f6e9b41de4dabf58b128c36b`。
