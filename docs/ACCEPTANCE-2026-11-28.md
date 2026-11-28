# emobox P1 / P2 与 Doona 交互增强验收记录

日期：2026-11-28
结论：源码构建、隔离真实配置验收及生产包安装后只读验收通过；emobox.service 已运行本轮构建。sing-box 未重启。

## 自动化验证

- `go test ./...`：通过。
- `go vet ./...`：通过。
- `go test -race ./...`：通过。
- `pnpm --dir ui test:setup`：通过，覆盖 URL 后端自动连接、认证失败、保存后端和手动编辑。
- `CHROME_BIN=/usr/bin/chromium pnpm --dir ui test:verify`：18/18 通过，包含虚拟滚动、原有代理交互、Ctrl+K 搜索、健康检查分类导航。
- `CHROME_BIN=/usr/bin/chromium node ui/test/collapse.mjs`：8/8 通过。
- `pnpm --dir ui type-check`、`pnpm --dir ui lint`：通过。
- `make backend`：通过，完成 UI 构建、嵌入、Go vet/test 和生产二进制构建。
- `git diff --check`：通过。

## 真实运行环境只读检查

- emobox 与 sing-box systemd 服务均为 active；验收前后 MainPID 未变化。
- `/api/ping` 返回 200；未携带面板令牌访问 `/api/state` 返回 401，认证边界正常。
- 以只读 root 请求验证了当前生产服务数据；令牌内容没有输出。
- 实际 sing-box 版本：`v1.14.4-reF1nd`。
- 实际配置文件 stat 与当前服务 API 返回的配置字节数、mtime 一致。
- 实际配置：2 个入站、22 个出站、7 个 DNS server 条目、6 条 DNS 规则。
- DNS：1 个 hosts、4 个 HTTPS 上游、2 个 group；最终 DNS 为 `dns-proxy`；日志等级为 `warn`，因此没有逐条 DNS 查询日志是预期行为。
- 新源码隔离实例使用真实 sing-box 配置进行只读探测：4 个可探测 HTTPS 上游全部成功。
- 独立协议连通性：UDP、TCP、TLS、DoH、DoH3 成功；DoQ 在 Quad9 `dns.quad9.net:853` 成功。Cloudflare / Google 的 DoQ 端点超时，不作为实现失败结论。
- 节点 API：11 个手动 Shadowsocks 节点；订阅列表为空（0 条）。
- Clash API：10 个代理组、14 个节点；当前活动连接 8 条；版本 API 返回 `sing-box v1.14.4-reF1nd`。
- 历史：1 小时窗口 59 个采样桶，3540 个采样秒，覆盖率约 98.33%；上传累计约 581,407,493 B、下载累计约 423,142,272 B；平均速率约 164,239 B/s 与 119,531 B/s。旧记录没有真实峰值采样，峰值显示为“暂无可用峰值”，不伪造数值。
- DNS 查询记录 0 条，符合 `log.level=warn`；事件 feed 当前 0 条。
- eBPF 入站存在，但策略模式为 `off`，UID 列表为空；面板应展示“已配置但策略关闭”，不能误报为正在执行策略。
- 进程 RSS：emobox 约 19.5 MB，sing-box 约 92.1 MB，合计约 111.6 MB；API total 与 app + kernel 之和一致。

## 最新源码隔离验收

- 使用本轮新构建二进制，以 `--dry-run`、独立临时状态目录、独立监听端口启动；读取真实 sing-box 配置，不写入生产配置或状态目录。
- 认证测试：未授权 401、授权 200。
- API version 10，能力列表 17 项；入站、捕获模式、配置字节数和 mtime 与真实配置匹配。
- DNS、节点、订阅、历史、事件、策略、Clash API 等只读 GET 请求均成功。
- 隔离实例曾验证嵌入 UI 入口可正常返回；本次最终 pacman 包在独立临时工作树中重新构建 UI，因此其 index 文件哈希与此前工作树 `ui/dist/index.html` 不同。生产服务引用的主 JS、CSS、manifest、service worker 和图标资源均已逐项请求并返回 200。
- 临时进程、临时状态目录和临时测试文件均已清理。

## 生产部署阻断（安装前发现，现已解除）

安装前生产服务仍运行 `emobox 1.0.0-1`，API 仅暴露 12 项能力；本轮源码有 17 项能力。`make backend` 不负责安装系统包，因此随后按 pacman 包流程构建并安装了 `1.0.0-2`。详见下方安装记录。

## 安装与生产服务最终核验（17:10 CST）

- 发现 `/usr/bin/emobox` 由 pacman 包 `emobox 1.0.0-1` 管理，因此未直接覆盖文件；按项目 PKGBUILD 规则从当前完整工作树快照构建本地 `emobox 1.0.0-2` 包。
- `pacman -U` 安装成功，当前包版本 `emobox 1.0.0-2`；新二进制 SHA-256：`56c329aa0b476dbff2af80331578a16142b21e25ba14ab8bc01ce5c7fa94ce46`。
- 原 `/usr/bin/emobox` 已备份至 `/var/lib/emobox/rollback/emobox-1.0.0-1`（root-only），SHA-256：`0baf37fc5b9dc286347f052e894c5cbf1f2ee61d7b762f625af971ffce45f94c`。
- `emobox.service` 已重启并 active，MainPID 从 2148071 变为 3135801；`sing-box.service` 未重启，MainPID 始终为 2150457。
- 生产 `/api/ping` 返回 200；未认证 `/api/state` 返回 401；使用本机令牌的只读验收 `/api/state` 返回 200，API version 10、17 项能力，入站 `mixed`、`ebpf`。
- 生产只读 GET：DNS、节点、订阅、历史、DNS 查询、事件、Clash 代理组、Clash 连接、eBPF 策略、内存均返回 HTTP 200 且 `ok=true`。
- 生产首页返回 200；所有首页直接引用的 JS/CSS、manifest、service worker 和图标资源均返回 200。主 JS 文件为 `index-_jQv-rlq.js`（524,965 bytes）。
- 未授权请求仍正确返回 401；访问令牌没有输出或更改。
- 没有改动 sing-box 配置，没有 commit/push。
