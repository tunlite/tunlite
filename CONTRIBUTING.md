# 为 Tunlite 贡献代码

提交架构或产品变更前，请先阅读 [项目方向](docs/PROJECT_DIRECTION.md)和
[Git 开发与仓库治理规范](docs/GIT_GOVERNANCE.md)。前者定义 SSH 聚焦、Go 单文件、原生
每 Connection 服务和未来 Driver 边界，后者定义分支、Commit、Review、发布和归档规则。

## 基本原则

- v1 只正式交付内置 SSH Driver，但通用 Connection、ExecutionPlan 和 Service Adapter
  不能写成 SSH 专用。
- 不新增管理全部 Connection 的中心常驻进程、控制 socket 或全局 reconcile。
- 不自造传输协议；继续调用用户已经信任的系统 Provider。
- 机器接口必须保持 `--json`、稳定退出码、`--non-interactive`、`--dry-run`、结构化
  action 和逐项部分失败语义。
- 平台能力不同就通过 Capability 和支持矩阵如实表达，不能静默降级。
- 外部 Driver 协议仍是未来实验范围，不能为了一个假想生态提前冻结。

## 多版本共存的开发检查

按[项目方向](docs/PROJECT_DIRECTION.md)设计，示例和评审表见[兼容性附录](docs/COMPATIBILITY_GUIDE.md)。假设用户同时打开旧 CLI、新 CLI 和未来的
Desktop，Agent 也可能在编辑期间修改同一条连接。入口只负责交互，解析、默认值、风险
判断、生命周期和恢复逻辑由共享代码实现。不得依赖其他安装的位置、版本号或注册信息。

1. **确定数据归属。** 能实时计算的状态不写回声明。可丢弃的缓存、本机服务绑定、客户端
   偏好各自保存。只有可迁移的连接意图进入公共配置。新增字段要说明缺省、空值、单位、
   枚举和安全含义，验证同一旧声明生成的监听地址、权限和执行计划仍符合原有约定。
2. **先验证再执行。** 分别核对公共格式、Driver 能力、本机记录和服务身份。严格解码下
   新的可选字段也可能让旧程序拒绝整份文件。不得静默丢字段、把损坏数据当空配置或把
   未知服务当成可覆盖对象。区分格式过新、数据损坏、能力缺失和服务漂移，分别指明
   升级、恢复或修复路径。拒绝操作必须发生在产生副作用之前。
3. **避免覆盖并发修改。** 复用跨进程锁及既有锁顺序。提交时在锁内重读、校验版本与操作
   对象，对照用户确认时的快照，保留其他变更。目标已被替换、同字段冲突或风险变化时
   中止并提示刷新。只提交本次补丁，校验后原子替换。文件与系统服务联动时测试中途失败、
   补偿及恢复，不能把一次文件替换当作整个操作成功。
4. **保护现有连接。** 查看、安装、升级不触发迁移或重启。确需迁移时按产品规范显式
   确认、备份原文并在锁内校验和提交，覆盖中断恢复。托管任务不得依赖客户端进程或
   安装路径。测试时区分会随持有者退出的前台任务和系统托管的两种后台模式。

为受影响的路径添加可重复的回归测试，覆盖成功、拒绝且无副作用及恢复路径。在 PR 中
列出[跨版本验收矩阵](docs/VERSIONING.md#跨版本验收)对应场景、实测结果和待发布验收项。

## 开发环境

需要 Go 1.25 或更高版本。Release 统一使用当前支持的 Go 1.26 工具链；运行时端到端测试
还需要系统 OpenSSH。

```bash
git clone https://github.com/tunlite/tunlite.git
cd tunlite
go run ./cmd/tunlite help
go test ./...
go test -race ./...
go vet ./...
```

普通测试不修改真实原生服务。真实测试必须显式开启：

```bash
TUNLITE_REAL_SSH=1 go test ./internal/cli \
  -run TestRealOpenSSHAllForwardTypes -count=1 -v

TUNLITE_REAL_SERVICE=1 go test ./internal/service \
  -run TestRealNativeServiceLifecycle -count=1 -v
```

原生服务测试会使用临时、唯一名称并在测试结束后清理。新增平台逻辑时，必须同时提供无特权
自动测试；真机测试不能替代可重复的普通测试。

## 提交要求

1. 从最新 `main` 创建符合治理规范的短期独立分支。
2. 修改公共 JSON 行为时同步更新 Schema、Capability、Agent Skill 契约测试和版本说明。
3. 修改原生服务时覆盖幂等、漂移、并发、失败回滚和声明所有权。
4. 确认 test、race、vet 和相关真实测试通过。
5. Pull Request 说明改变了什么、为什么，以及兼容和安全影响。

Commit 和 Pull Request 标题必须使用 Conventional Commits（`feat:`、`fix:`、`docs:` 等）；
默认使用 Squash Merge，详细规则见 [Git 开发与仓库治理规范](docs/GIT_GOVERNANCE.md)。

Bug 和功能建议可以提交公开 Issue；安全问题请按 [SECURITY.md](SECURITY.md) 私下报告。
贡献内容按 [MIT License](LICENSE) 授权。

## 历史 Node 实现

V1 主线不再携带 Node runtime、测试或 npm package。冻结的完整 0.10.3 源码由 Git tag
`v0.10.3` 永久保存。历史版本如确需安全修复，必须从该 Tag 创建专用维护分支，不能把
Node 实现重新并入 V1 主线。
