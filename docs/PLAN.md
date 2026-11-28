# emobox 实施计划

> 状态：Phase 0-2 已完成（2026-11-28：仓库合流 + zashboard 导入 + backend emobox 化 + 内嵌 UI 全绿）；Phase 3 页面已落地首版（token 门、订阅、分应用策略、服务与配置、流量历史、DNS 统计、多主题走 zashboard 上游主题体系），Phase 4-5 待实施。
> 计划批准于 2026-11-28（本仓库创建 + 本文档为已批准落地范围；实现工作另行推进）。
> 2026-11-28 修订：仓库名 dracbox 改为 emobox；主题定位由「Dracula 默认」改为「多主题支持，Dracula 为新增 palette 之一」。

## 背景与目标

- 诉求：不再维护 `sing-box-panel` + `dracpanel` 两个包/两个门面，**一个仓库一个项目完成全部功能**；UI 不从 0 写，**在成熟项目（zashboard，MIT）基础上修改**；**支持多种主题**（不锁定单一配色，Dracula 为新增 palette 之一）；功能优先补：订阅/节点管理、分应用策略 UI、流量可视化、页面信息架构（四项全选）。
- 勘察结论（2026-11-28）：`emoeem/dracpanel` 本来就是 monorepo，`backend/` 是 Go 1.25 后端（47 个 /api 端点、`APIVersion = 10`、订阅/分应用 eBPF 策略/配置事务管线/流量历史/DNS 统计全部实现，17 个 Go 测试），`src/` 是 React 19 UI；打包层却拆成 `sing-box-panel`（预编译二进制包）+ `dracpanel`（纯 UI dist 包）+ zashboard 附加 UI，共三个门面。
- 「恢复 pkgbuild 仓库内容」已核实：`/media/emo/code/pkgbuild` git 干净、四个 sing-box 系包目录完整在位、`removals/` 只是历史墓碑，没有内容丢失；本机未安装属于正常状态，安装放在 Phase 5。
- 目标架构：**GitHub 仓库 emoeem/dracpanel 直接改名为 emoeem/emobox**（保留全部 git 历史/issue），`src/`（React UI）整体替换为 zashboard fork（Vue3.5 + Vite8 + Tailwind4 + Pinia，MIT），`backend/` 原样迁移并小幅适配；UI dist 用 `go:embed` 打进二进制，最终产物**一个二进制 + 一个 systemd unit**。

## Phase 0 新名查重（已完成）

- 初版名 `dracbox`（Dracula + sing-box）查重：AUR ResultCount=0，GitHub total_count=0，无占用；仓库 `emoeem/dracbox` 已据此创建。
- 2026-11-28 改名 `emobox`：AUR `rpc/v5/search/emobox` ResultCount=0；GitHub `search/repositories?q=emobox+in:name` 命中 11 个同名仓库（emo-box/EmoBox、tiandukai/emoBox 等），均为无关第三方项目，GitHub 仓库名仅在命名空间内唯一，`emoeem/emobox` 无冲突。改名已执行：`gh api repos/emoeem/dracbox -X PATCH -f name=emobox`（GitHub 对旧名自动重定向，本地 remote 已同步更新）。

## Phase 1 仓库重组（emoeem/dracpanel 改名 emobox）

1. 本地 clone `emoeem/dracpanel`，GitHub 端改名为 `emobox`，本地 remote 更新。
2. `git mv src ui` 后整目录删除 React UI 的源文件（保留 git 历史可回溯），把 zashboard fork 作为新 `ui/` 导入：以实现时的最新 stable tag（不低于 v3.29.1）为基线，写入 `ui/UPSTREAM.md`（upstream repo、基线 commit、同步流程：`git remote add upstream …` + `git fetch` + `git merge` 手动同步，不引入自动化）。
3. `backend/` 不动目录位置，module 路径改为 `github.com/emoeem/emobox/backend`（go.mod + import path 全量替换，`go build` 验证）。
4. 仓库 CI（`.github/workflows/ci.yml`）改两处：job `check` 指向 `ui/`（pnpm install/lint/test/build），job `backend` 不变；`scripts/build-source-tarball.sh` 若保留则同步改名（打包改为源码构建后此脚本可删，见 Phase 4）。

## Phase 2 后端适配（改动最小化）

1. `go:embed`：`backend/internal/httpapi` 新增 `//go:embed all:ui`（构建时把 `ui/dist` 拷入 embed 目录），`serveStatic` 优先读磁盘 `ui_dir`，`ui_dir` 未配置/不存在时回落 embedded FS。开发用磁盘、打包用 embed，行为兼容。
2. settings 默认值改名：`state_dir=/var/lib/emobox`、配置 flag 默认 `/etc/emobox/panel.json`、删除 `zashboard_dir`（合并后 `/dash` 退役，UI 即 zashboard）；`panel.json` 解析对未知字段保持宽容（旧文件迁移后多出的 `ui_dir` 不报错）。
3. `settings.Version` 抬到 `1.0.0`（合并是版本线起点）；APIVersion/features 契约不动（47 端点与新 UI 的对接全部复用，capability negotiation 已有）。
4. Go 测试跟随改名，新增 panel.json 迁移字段解析用例。

## Phase 3 UI 集成（zashboard 基础上改，多主题 + 四功能）

1. **多主题**：zashboard 既有主题体系全保留（flclash 明暗、AMOLED、nord、catppuccin 等原样可用），新增 Dracula palette（globals.css 同款色值：`#282a36` `#21222c` `#50fa7b` `#ff79c6` `#8be9fd` `#bd93f9` `#ffb86c`）进主题列表；默认主题可配置（`panel.json` 增加可选 `default_theme` 字段，后端随 `/api/state` 下发，未配置时用 zashboard 上游默认），不做单一配色锁定。
2. **面板接入层**：token 登录门（对应 React 版 PanelGate，token 存 localStorage，请求带 `X-Panel-Token` 头）；`/api/state` 能力探测（features 集合降级）；Panel API client（对齐 47 端点，Vue3 + TS）。
3. **新页面**（全部走既有后端端点，不新增后端能力）：
   - 订阅管理：列表/新增/更新/应用/定时 + userinfo 流量条 + 节点排除（`/api/subscriptions*`、`/api/nodes*`）
   - 分应用策略：off/blacklist/whitelist 模式 + uid 勾选器（`/api/apps` 聚合桌面应用与进程）+ eBPF 探针状态（`/api/ebpf/probe`）
   - 服务与配置：服务启停/重启/重载、配置校验/备份/回滚列表、journal 日志（`/api/service`、`/api/config*`、`/api/journal`）
   - 流量可视化：`/api/history` 折线（复用 zashboard 既有图表组件）+ 连接表聚合视图
   - DNS 统计：`/api/dns`、`/api/dns/queries`
4. **页面信息架构**：zashboard 侧边栏新增「面板」分组（订阅/策略/服务/历史），clash 原生页（代理/连接/规则/日志）保持原样不动；快捷键与移动端底部导航沿用 zashboard 行为。
5. 测试：为 Panel API client 与各新页面核心逻辑补 vitest 用例（zashboard 既有测试保留）。

## Phase 4 pkgbuild 仓库打包与治理

1. 新建 `packages/emobox/PKGBUILD`：**改为源码构建**（`source=git+https://github.com/emoeem/emobox.git#tag=`，`makedepends=('go' 'nodejs' 'pnpm')`，build() 先 `pnpm build` 再 `go build`），`depends=('sing-box')`、`provides/conflicts/replaces=('sing-box-panel' 'dracpanel' 'dracula-panel-for-sing-box')`、`options=('!strip')`、`install=emobox.install`。若 builder 容器缺 pnpm，在 `.github/builder` 镜像加一行并经 `builder.yml` 重建（fallback：退回「上游 CI 构建 dist+二进制、提交 tarball」的现有模式）。
2. `emobox.install`：post_install 迁移：`/etc/sing-box-panel/panel.json` 迁到 `/etc/emobox/panel.json`（存在才迁，幂等）、`/var/lib/sing-box-panel/token` 迁到 `/var/lib/emobox/token`（0600 root）、提示 `systemctl re-enable emobox`；DEPLOYMENT 说明 `services.api` 的 CORS 白名单保持 `http://127.0.0.1:9096`（UI 改由 9096 同源托管后唯一需要 CORS 的仍是 9091 daemon API）。
3. 删除旧包：`scripts/remove-package.sh dracpanel` 与 `remove-package.sh sing-box-panel`（自动写墓碑、`remove.yml` 从 `repo` Release 清除；先删目录再留墓碑，脚本一次提交完成）。
4. 配套清单：`config/package-updates.txt` 两条 manual 行合一；`scripts/data/smoke-tests.yaml` 合并条目（binaries: [emobox] + ui 探测）；`scripts/data/package-resources.yaml` 改名；`tests/test-build-strategy.sh` 的 data/source 成员集合与计数同步；`README.md` 包表与计数（`scripts/count-packages.sh`）；`docs/BUILD-STRATEGY.md`、`docs/DEPENDENCY-MANAGEMENT.md` 归类表；`CURRENT-STATUS.md` 追加决策记录；`.SRCINFO` 用 `makepkg --printsrcinfo` 重生成（check-package.sh 强制 diff 一致）。
5. 新包 `.build-strategy` = `source`（现在是真源码构建；Go 产物 CGO_ENABLED=0 静态、无 SONAME 面；`depends=('sing-box')` 是子进程依赖，说明注释写明）。

## Phase 5 本机安装与端到端验证

1. `pacman -S sing-box-ebpf sing-box-rule-sets` + `pacman -U emobox-…-x86_64.pkg.tar.zst`（本机无旧包冲突；按会话既有 config.json 模板写入 `/etc/sing-box/config.json`）。
2. 端到端：`systemctl enable --now sing-box emobox`，curl `/api/state`（api_version=10 + features + default_theme），浏览器过 UI（token 登录门、订阅添加 mock 订阅、分应用策略切 whitelist、流量历史出线、主题切换器在 Dracula 与其余主题间往返），`/api/ebpf/probe` 返回 JSON。
3. 回归：pkgbuild 仓库跑 `scripts/run-static-checks.sh` + `tests/run-all.sh --fast`（基线 126 passed / 0 failed 不回退）；emobox 仓库跑 `pnpm test` + `go vet ./... && go test ./...`。

## 提交与发布边界

所有 git commit 在本地执行、conventional 前缀；**push（改名后的 emobox 仓库、pkgbuild 的删除/新增提交）与 GitHub Release 发布需要单独确认**：emoeem/pkgbuild 的 PROJECT-GOVERNANCE.md 第 7 条要求人工提交/推送显式授权，计划批准不等于 push 授权。本文档仓库的首个 docs 提交按用户指示直接 push，属已授权范围。

## 风险与回退

- builder 缺 pnpm：fallback 回 tarball 流（Phase 4.1 预置）。
- zashboard fork 上游演进冲突：`ui/UPSTREAM.md` 记录基线，同步是手动 merge，冲突面只在新页面目录。
- 旧包在装用户的迁移：replaces 链已覆盖 sing-box-panel/dracpanel/dracula-panel-for-sing-box；panel.json/token 由 install 脚本迁移。
- React UI 报废风险：git 历史完整保留在改名后的仓库里，可随时回溯。
