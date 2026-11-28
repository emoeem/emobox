# Doona 交互与数据准确性改进记录

日期：2026-11-28
范围：emobox 面板 P1 / P2 数据正确性修复，以及 Doona 风格的观测与导航交互增强。

## 数据口径

### 流量历史

- sing-box Clash API `/traffic` 的 `up` / `down` 是瞬时 Bytes/s。
- 新采样记录累计每次成功采样的一秒速率值作为采样期间的估算字节数，并记录成功采样次数 `samples`、该分钟观测到的峰值 `up_peak` / `down_peak`。
- 历史点的 `up` / `down` 是成功采样期间的平均 Bytes/s；`up_bytes` / `down_bytes` 是采样期间估算字节数；`coverage` 是该桶的采样覆盖率。
- 区间 Summary 的平均速率按累计估算字节数除以成功采样秒数计算；Summary 覆盖率相对用户选定的完整时间范围计算。
- 缺失桶在图表中输出 `null` 速率，明确呈现采样缺口，不绘制为零流量。
- 旧 JSONL 记录没有 `samples` 字段时，按完整 60 秒分钟桶兼容读取。旧数据没有真实峰值采样，UI 显示“暂无可用峰值”，不伪造峰值。
- 出站流量来自 `/connections` 的连接下载计数器差值，只显示独立累计字节数；不使用 `/traffic` 的采样次数推算出站平均速率。

### DNS

- UDP / TCP / TLS / DoH 保留各自真实协议实现。
- DNS-over-QUIC 使用 quic-go，ALPN `doq`、TLS 1.3、RFC 9250 两字节长度前缀。
- DoH3 使用 quic-go HTTP/3 Transport，并验证响应确实协商 HTTP/3；不会回退到 HTTP/1.1 或 HTTP/2 冒充 H3。
- DNS 响应校验 QR 标志和查询 ID。NXDOMAIN 视为有效 DNS 响应，不与传输错误混淆。
- `hosts` / `local` 等本地上游不做无意义网络延迟探测；没有可探测上游时明确显示“不适用”。探测缓存按上游配置集合区分。
- journal 解析的状态只有在日志明确表达响应成功时标记 `ok`；NXDOMAIN、失败和未知状态分开。时间戳尊重 journal 的 RFC3339 时区偏移。journalctl 读取失败与“没有记录”分开说明。

### 操作与系统指标

- 面板写操作统一检查 HTTP JSON 响应中的 `ok` 字段，`ok:false` 不再触发成功提示。
- 总览节点数量读取真实 `/api/nodes` 出站清单，不再把订阅元数据的 node_count 合计误当作真实节点数。
- 内存指标标明为 emobox 与 sing-box 进程 RSS，分开展示，不称作整机内存使用量。
- 健康检查将正常、需关注、异常、未验证和不适用分开；未执行 DNS 探测不会显示为探测成功；未使用 eBPF 不会被误报为故障。

## Doona 风格交互

- 全局命令搜索：Ctrl+K / ⌘K、侧栏搜索入口、页面/设置/节点搜索、方向键和 Enter 导航。
- DNS 查询与事件记录可打开详情视图；DNS 详情可生成只读分流规则 JSON 草稿、选择真实出站并复制，或跳转到配置编辑器手动核对，不会自动写配置。
- 系统健康页显示由 `/api/state.features` 返回的后端能力矩阵。
- DNS 查询、事件请求失败与真实空列表区分；DNS、事件、节点首屏加载使用骨架占位。事件页明确标出手动读取状态、最近成功读取时间与最多 200 条的范围。
- 历史图表呈现采样缺口和覆盖率。

## 验证

- `go test ./...`
- `go vet ./...`
- `pnpm --dir ui type-check`
- `pnpm --dir ui lint`
- `pnpm --dir ui test:verify`（包含 Ctrl+K、搜索系统健康页、导航和关闭行为）
- `node ui/test/collapse.mjs`
- `pnpm --dir ui build`

真实 sing-box 服务和运行配置未被重启或修改。面板 API 的逐项真实值对照仍需在已登录会话下进行；浏览器测试使用项目测试 harness，不等同于真实生产环境验收。
