# goldtool — 黄金珠宝以旧换新对账与合规报告自动化工具

面向黄金珠宝连锁门店「以旧换新」业务的每日批量对账与税务合规报告工具。读取各门店当日回传的以旧换新单据，结合基准金价与成色折算参数，依次完成旧金折价计算、应纳税额核定（增值税/附加税/消费税）、新旧商品库存编码匹配、置换差价与门店日结台账生成，最终输出供财务与税务审计使用的对账表与合规报表。

## 主要特性

- **批量对账**：扫描输入目录中的单据 JSON 文件，自动完成折价、计税、编码匹配、台账汇总。
- **预演模式（dry-run）**：`preview` 子命令在不正式入账的前提下预览结果，输出写入 `<out>/preview`。
- **幂等执行**：基于「单据内容 + 配置 + 模式」生成确定性批次 ID，重复执行同一批次不会重复入账。
- **断点续跑**：每处理完一张单据即写状态检查点，进程中断后再次运行自动从断点继续；结构错误单据计入部分失败汇总。
- **合规边界**：金价生效时间窗口与成色折扣系数在配置中锁定，超窗口或成色不在允许范围的单据单独标记待人工处理。
- **审计日志**：全部操作记录随状态持久化，输出到合规报表的 `audit_log` 字段。
- **纯本地文件**：不依赖任何外部服务、账号或网络，全部基于本地文件与标准库实现。

## 项目结构

```
cmd/goldtool/        CLI 入口（run / preview 子命令）
internal/config/     配置加载与校验（基准金价、窗口、成色系数、税率、库存）
internal/document/   以旧换新单据解析与校验
internal/money/      金额舍入工具
internal/pricing/    旧金折价计算
internal/tax/        增值税/附加税/消费税核定
internal/inventory/  新旧商品库存编码匹配
internal/ledger/     门店日结台账汇总
internal/state/      批次状态、幂等、断点续跑、审计日志
internal/report/     对账表（CSV）与合规报表（JSON）输出
internal/reconcile/  流水线编排（并发 worker、预演、部分失败、续跑）
examples/            示例配置与单据
```

## 输入

- **配置文件**（`--config`）：JSON，见 `config.example.json`。
  - `price.benchmark_price`：基准金价（元/克）。
  - `price.window.start`/`end`：金价生效时间窗口。
  - `purities`：成色代码 → 折扣系数（`(0,1]`）。
  - `tax`：增值税率、是否含税、附加税率、消费税率、计税基数（`difference` 或 `newprice`）。
  - `inventory.products`：商品库存编码、名称、克重、基础价。
- **单据目录**（`--input`）：目录下所有 `.json` 文件，每个文件可为单条对象或数组。字段：
  - `doc_id`、`store_id`、`store_name`、`old_gold_weight`、`purity`、`new_gold_price`、`labor_fee`、`new_product_code`、`old_product_code`（可选）、`trade_time`（RFC3339）。

## 输出

写入 `--out`（预演模式写入 `<out>/preview`）：

- `compliance_report.json` — 合规报表（汇总、门店台账、明细、待人工项、审计日志）。
- `reconciliation.csv` — 逐单据对账表。
- `store_ledger.csv` — 门店日结台账。
- `manual_items.csv` — 待人工处理单据清单。

## 主要命令

```bash
# 预演（不入账，结果写入 ./out/preview）
go run ./cmd/goldtool preview --input ./examples/input --config ./examples/config.json --out ./out --state ./state

# 正式对账（入账，结果写入 ./out）
go run ./cmd/goldtool run --input ./examples/input --config ./examples/config.json --out ./out --state ./state

# 指定并发 worker 数
go run ./cmd/goldtool run --input ./examples/input --config ./examples/config.json --workers 4
```

退出码：成功为 `0`；部分失败（存在结构错误单据）或被取消时为非 `0`，同时仍会输出已完成部分的汇总。

## 测试

```bash
go test -timeout=120s -count=1 ./...
```

测试覆盖：正常路径、错误路径、状态迁移（预演→入账）、并发处理、上下文取消、断点续跑与幂等重跑，且不依赖任何外部服务。

## Docker

镜像使用与 Go 1.26 一致的 `golang:1.26` 构建阶段，最终镜像为 distroless，仅保留可执行文件并设为入口点，支持 `amd64` 与 `arm64`。

```bash
# 构建（amd64）
docker build -t goldtool:1.26 .

# 多架构构建
docker buildx build --platform linux/amd64,linux/arm64 -t goldtool:1.26 .

# 预演
docker run --rm \
  -v "$(pwd)/examples:/data" \
  -v "$(pwd)/out:/out" \
  goldtool:1.26 preview --input /data/input --config /data/config.json --out /out --state /out/state

# 正式对账
docker run --rm \
  -v "$(pwd)/examples:/data" \
  -v "$(pwd)/out:/out" \
  goldtool:1.26 run --input /data/input --config /data/config.json --out /out --state /out/state
```
