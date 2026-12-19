# 计费回归测试

首轮验证的计费代码为 `012dd90`。在 tools 仓库根目录运行，只加载计费测试文件。用例使用固定日期和内存中的计费配置。

```sh
go test -count=1 -timeout=60s ./test/charg*_test.go
```

`Outlay` 按开台起点累计使用时间，先补足应计时长，再按模式匹配单价。只有按分钟计费（模式 1）可以使用 `MoneyTransfer` 反算。普通时段和阶梯计费都遵循此限制。其他模式和未知模式返回原开始时间作为起止时间，明细为 `nil`。

## 按场景复测

`member0` 表示普通用户，`member1` 表示会员。失败时可从输出中复制完整用例名，按下面的方式指定 `-run`。记录问题时一并保留 `git rev-parse --short HEAD` 的结果、用例名、期望值和实际值。

```sh
# 复测周期进位、拆分同价时段、跨天调价和封顶
go test -count=1 -timeout=60s -run '^(TestEqualRatePeriods|TestChargeCycle.*|TestCustomCycleRates)$' ./test/charg*_test.go

# 检查反算准入和普通时段金额精度
go test -count=1 -v -run '^(TestMoneyTransferMode|TestMinutePricePrecision)$' ./test/charg*_test.go

# 周一零点开台，按周一的夜间价计费
go test -count=1 -v -run '^TestChargeRules$/^周一零点新开台$' ./test/charg*_test.go

# 周日 23:00 到周一 00:20，普通用户
go test -count=1 -v -run '^TestMidnightDayRates$/^member0$/^from-60$/^to20$' ./test/charg*_test.go

# 五一两个封顶时段
go test -count=1 -v -run '^TestChargeCaps$/^五一分段封顶$' ./test/charg*_test.go

# 25 分钟一个周期，使用 65 分钟，对照两种跨档方式
go test -count=1 -v -run '^TestTierRoundTrips$/^mode1[01]$/^member0$/^minutes65$' ./test/charg*_test.go
```

## 用例与预期

| 文件 | 测试 | 核对内容 |
| --- | --- | --- |
| [chargeCycle_test.go](chargeCycle_test.go) | `TestEqualRatePeriods`、`TestChargeCycleBoundary` | 整笔按周期进位，日间和跨日拆成三段后核对金额与计费分钟 |
| [chargeCycle_test.go](chargeCycle_test.go) | `TestCustomCycleRates`、`TestChargeCyclePriceChange` | 8 种自定义周期，普通和会员跨入星期、节日时段，补足的分钟跨过调价点 |
| [chargeCycle_test.go](chargeCycle_test.go) | `TestChargeCycleCaps`、`TestChargeCycleOvernight` | 补足周期后按小时核对封顶，跨夜时段沿用原夜场价格 |
| [chargeRules_test.go](chargeRules_test.go) | `TestChargeRules` | 星期、节假日分组、会员、规则优先级、免费首档、金额反算 |
| [chargeRules_test.go](chargeRules_test.go) | `TestChargeCaps` | 普通、星期、节假日和跨夜封顶，明细合计与应收一致 |
| [chargeRules_test.go](chargeRules_test.go) | `TestStairCycleBoundary`、`TestStairDetails`、`TestChargeRoundTrip`、`TestChargeEmptyPeriods` | 周期进位、同小时内换档、快照复用和空配置 |
| [chargeMatrix_test.go](chargeMatrix_test.go) | `TestMidnightDayRates`、`TestMidnightGap` | 2 种身份 × 15 个开始时间 × 18 个结束时间，另测 2 种收费时段缺失情况 |
| [chargeMatrix_test.go](chargeMatrix_test.go) | `TestTierRoundTrips` | 11 种模式 × 2 种身份 × 23 种时长，核对所有模式应收，模式 1 另验反算时间与回算金额 |
| [chargeRules_test.go](chargeRules_test.go) | `TestMoneyTransferMode`、`TestMinutePricePrecision` | 模式 0 至 12 的反算准入，普通时段跨日正算保留分以下精度 |
| [charging_test.go](charging_test.go)、[chargingModeTransfer_test.go](chargingModeTransfer_test.go) | 原有计费测试 | 跨月、跨年、阶梯、无效周期和金额反算等 |

### 计费周期与实测案例

- **自定义周期**。模式 10 和 11 均按完整周期收费。每 25 分钟一个周期，使用 25、26、50、51 分钟分别按 25、50、50、75 分钟计费。开台时间和实际结束时间不变。
- **跨价格时段**。11:50 至 12:16 使用 26 分钟，按 50 分钟计至 12:40。中午 12 点从 60 元/小时涨至 120 元/小时。模式 10 按每个周期起点计价，25 + 50 = 75 元。模式 11 按时段拆价，10 + 80 = 90 元。
- **同价拆段**。23:45 至次日 01:10 共 85 分钟，0 点和 1 点分别切换时段，每小时均为 60 元。模式 2、3 应收 90 元，模式 4、5 应收 120 元，模式 6 至 9 只对首段设置最低时长，应收 85 元。模式 10、11 设置 25 分钟周期时应收 100 元。

### 复核金额

- **跨日**。开始和结束时间以 2025-12-01 周一 00:00 为基准，`from` 和 `to` 表示相对分钟数。普通用户从 `-60` 到 `20`，周日 60 分钟按 60 元/小时，周一 20 分钟按 180 元/小时，共 80 分钟、120 元。
- **五一封顶**。120 元/小时，10:00 至 13:00 原价 360 元，单段封顶 300 元时应收 300 元。若改为 10:00 至 12:00 封顶 150 元、12:00 至 14:00 封顶 200 元，使用完整四小时应收 350 元。
- **阶梯跨档**。2026-04-30 23:40 开始，使用 65 分钟按 75 分钟收费，正算计费至次日 00:55。普通用户第一档 49.90 元/小时，第二档 100 元/小时。模式 10 按周期起点计价，75 分钟均用第一档，合计截到分为 62.37 元。模式 11 在第 60 分钟切换，第一档 60 分钟加第二档 15 分钟，共 74.90 元。
