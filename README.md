# emobox

多主题的 sing-box eBPF 单一面板：**一仓库 · 一项目 · 一包**。内置 Dracula 等多种配色主题。

- 后端 `backend/`：Go（自 emoeem/dracpanel 迁移），47 个 `/api` 端点，api_version 10；订阅抓取与应用、分应用 eBPF 策略（`include_uid`/`exclude_uid`）、配置事务管线（check → 备份 → 原子替换 → reload-first → 健康检查 → 回滚）、流量历史、DNS 统计、systemd 服务控制。
- 前端 `ui/`：以 [Zephyruso/zashboard](https://github.com/Zephyruso/zashboard)（MIT）为基线修改，**多主题支持**：zashboard 既有主题体系全保留，新增 Dracula palette，默认主题可配置，AMOLED 可选；clash 原生页（代理/连接/规则/日志）保持上游行为，新增面板分组页面。
- 产物：`go:embed` 把 UI dist 打进二进制，最终交付 **`/usr/bin/emobox` + `emobox.service`** 一个二进制一个单元；Arch 包在 [emoeem/pkgbuild](https://github.com/emoeem/pkgbuild) 的 `packages/emobox/`，替换旧 `sing-box-panel` + `dracpanel` 两包。

当前状态：Go + Vue 单体版本已具备本机运行与 Arch 打包路径；生产可用性仍需按 [docs/COMPLETION-PLAN.md](docs/COMPLETION-PLAN.md) 和发布验收清单逐项确认。架构与安全边界见 [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) 与 [SECURITY.md](SECURITY.md)。
