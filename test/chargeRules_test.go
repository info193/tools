package test

import (
	"fmt"
	"math"
	"testing"

	"github.com/info193/tools/utils"
)

// 验证同一份桌台快照的应收金额和可用时长。
func TestChargeRules(t *testing.T) {
	hours := func(rate string) []utils.CPHour {
		return []utils.CPHour{{Start: 0, End: 24, IdlePrice: rate, MemberPrice: "30"}}
	}
	base := &utils.ChargePeriodSetHour{Hour: hours("60")}
	night := &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: []utils.CPHour{{Start: 6, End: 22, IdlePrice: "120"}, {Start: 22, End: 6, IdlePrice: "60"}}}
	reversed := &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: []utils.CPHour{night.Hour[1], night.Hour[0]}}
	week := &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: hours("120")}
	holiday := &utils.ChargePeriodSetHoliday{Date: [][]string{{"01-01"}, {"05-01", "05-02", "05-04"}}, Hour: [][]utils.CPHour{hours("90"), hours("120")}}
	stairs := []utils.HourStairs{{Index: 0, IdlePrice: "60", MemberPrice: "30"}, {Index: 1, IdlePrice: "120", MemberPrice: "60"}}
	for _, tc := range []struct {
		name       string
		rules      utils.ChargePeriodAssembly
		start, end string
		member     int64
		amount     float64
	}{
		{"周一零点新开台", utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: hours("180")}, Week: night}, "2026-05-04 00:00", "2026-05-04 01:00", 0, 60},
		{"夜间时段排在前面且六点换价", utils.ChargePeriodAssembly{Week: reversed}, "2026-05-04 06:00", "2026-05-04 07:00", 0, 120},
		{"夜间开始后一分钟", utils.ChargePeriodAssembly{Week: night}, "2026-05-04 22:01", "2026-05-04 23:01", 0, 60},
		{"周一会员价", utils.ChargePeriodAssembly{Week: week}, "2026-05-04 10:00", "2026-05-04 11:00", 1, 30},
		{"周一整点开始", utils.ChargePeriodAssembly{Week: night}, "2026-05-04 22:00", "2026-05-04 23:00", 0, 60},
		{"周一整点结束", utils.ChargePeriodAssembly{Week: night}, "2026-05-04 21:00", "2026-05-04 22:00", 0, 120},
		{"跨夜时段延续", utils.ChargePeriodAssembly{Hour: base, Week: night}, "2026-05-04 23:00", "2026-05-05 01:00", 0, 120},
		{"周日到周一", utils.ChargePeriodAssembly{Hour: base, Week: week}, "2026-05-03 23:00", "2026-05-04 00:30", 0, 120},
		{"周日跨入周一节假日", utils.ChargePeriodAssembly{Hour: base, Week: week, Holiday: &utils.ChargePeriodSetHoliday{
			Date: [][]string{{"05-04"}}, Hour: [][]utils.CPHour{hours("180")},
		}}, "2026-05-03 23:00", "2026-05-04 00:20", 0, 120},
		{"第二个节假日分组", utils.ChargePeriodAssembly{Hour: base, Holiday: holiday}, "2026-05-01 10:00", "2026-05-01 11:00", 0, 120},
		{"组内日期超过分组数", utils.ChargePeriodAssembly{Hour: base, Holiday: holiday}, "2026-05-04 10:00", "2026-05-04 11:00", 0, 120},
		{"节假日会员", utils.ChargePeriodAssembly{Holiday: holiday}, "2026-05-02 10:00", "2026-05-02 11:00", 1, 30},
		{"节假日优先于周四", utils.ChargePeriodAssembly{Hour: base, Week: &utils.ChargePeriodSetWeek{Week: []int64{4}, Hour: hours("120")}, Holiday: holiday}, "2026-01-01 10:00", "2026-01-01 11:00", 0, 90},
		{"阶梯优先于节假日和星期", utils.ChargePeriodAssembly{Hour: base, Holiday: holiday, Week: week, HourStairs: stairs}, "2026-05-04 10:00", "2026-05-04 11:30", 0, 120},
		{"纯阶梯跨午夜", utils.ChargePeriodAssembly{HourStairs: stairs}, "2026-05-01 23:30", "2026-05-02 01:00", 0, 120},
		{"阶梯会员", utils.ChargePeriodAssembly{HourStairs: stairs}, "2026-05-01 10:00", "2026-05-01 11:30", 1, 60},
		{"免费首档", utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{{IdlePrice: "0"}, {Index: 1, IdlePrice: "60"}}}, "2026-05-01 10:00", "2026-05-01 11:15", 0, 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			price, _ := utils.NewChargeMode(tc.rules, tc.member, 1, 0).Outlay(tc.start, tc.end)
			if price != tc.amount {
				t.Errorf("应收 %.2f 元，实际 %.2f 元", tc.amount, price)
			}
			_, end, _ := utils.NewChargeModeTransfer(tc.rules, tc.member, 1, 0).MoneyTransfer(tc.amount, tc.start)
			if end != tc.end {
				t.Errorf("%.2f 元应到 %s，实际到 %s", tc.amount, tc.end, end)
			}
		})
	}
}

// 封顶只累计已计入应收的金额，各组各时段单独累计。
func TestChargeCaps(t *testing.T) {
	full := []utils.CPHour{{Start: 0, End: 24, IdlePrice: "60"}}
	holiday := []utils.CPHour{{Start: 0, End: 24, IdlePrice: "120"}}
	peaks := []utils.CPHour{{Start: 10, End: 12, IdlePrice: "80"}, {Start: 12, End: 14, IdlePrice: "100"}}
	cap150 := []utils.CPHour{{Start: 0, End: 24, IdlePrice: "150"}}
	for _, tc := range []struct {
		name       string
		rules      utils.ChargePeriodAssembly
		start, end string
		want       float64
	}{
		{"普通时段", utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: full, HourPeak: cap150}}, "2026-05-04 10:00", "2026-05-04 13:00", 150},
		{"星期未达封顶", utils.ChargePeriodAssembly{Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: full, HourPeak: cap150}}, "2026-05-04 10:00", "2026-05-04 12:00", 120},
		{"星期两个封顶时段", utils.ChargePeriodAssembly{Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: full, HourPeak: peaks}}, "2026-05-04 10:00", "2026-05-04 14:00", 180},
		{"星期不继承普通封顶", utils.ChargePeriodAssembly{
			Hour: &utils.ChargePeriodSetHour{Hour: full, HourPeak: cap150},
			Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: full},
		}, "2026-05-04 10:00", "2026-05-04 13:00", 180},
		{"星期", utils.ChargePeriodAssembly{Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: full, HourPeak: cap150}}, "2026-05-04 10:00", "2026-05-04 13:00", 150},
		{"节日分组", utils.ChargePeriodAssembly{Holiday: &utils.ChargePeriodSetHoliday{Date: [][]string{{"05-01"}, {"05-04"}}, Hour: [][]utils.CPHour{full, full}, HourPeak: [][]utils.CPHour{nil, cap150}}}, "2026-05-04 10:00", "2026-05-04 13:00", 150},
		{"节日两个封顶时段", utils.ChargePeriodAssembly{Holiday: &utils.ChargePeriodSetHoliday{Date: [][]string{{"05-04"}}, Hour: [][]utils.CPHour{full}, HourPeak: [][]utils.CPHour{peaks}}}, "2026-05-04 10:00", "2026-05-04 14:00", 180},
		{"五一三小时封顶", utils.ChargePeriodAssembly{Holiday: &utils.ChargePeriodSetHoliday{
			Date: [][]string{{"05-01"}}, Hour: [][]utils.CPHour{holiday},
			HourPeak: [][]utils.CPHour{{{Start: 0, End: 24, IdlePrice: "300"}}},
		}}, "2026-05-01 10:00", "2026-05-01 13:00", 300},
		{"五一分段封顶", utils.ChargePeriodAssembly{Holiday: &utils.ChargePeriodSetHoliday{
			Date: [][]string{{"05-01"}}, Hour: [][]utils.CPHour{holiday},
			HourPeak: [][]utils.CPHour{{{Start: 10, End: 12, IdlePrice: "150"}, {Start: 12, End: 14, IdlePrice: "200"}}},
		}}, "2026-05-01 10:00", "2026-05-01 14:00", 350},
		{"跨夜封顶", utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: full, HourPeak: []utils.CPHour{{Start: 22, End: 6, IdlePrice: "90"}}}}, "2026-05-04 23:00", "2026-05-05 01:00", 90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			price, items := utils.NewChargeMode(tc.rules, 0, 1, 0).Outlay(tc.start, tc.end)
			var sum float64
			for _, item := range items {
				if item.HourPeak == 1 {
					sum += item.HourPeakPrice
				} else {
					sum += item.Price
				}
			}
			if price != tc.want || sum != tc.want {
				t.Fatalf("应收 %.2f 元，实际 %.2f 元，明细合计 %.2f 元", tc.want, price, sum)
			}
		})
	}
}

// 自定义周期从开台开始累计，跨档只进位一次。
func TestStairCycleBoundary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mode   int64
		second string
		want   float64
	}{
		{"普通周期同价", 10, "60", 75},
		{"跨时段周期同价", 11, "60", 75},
		{"普通周期按起点单价", 10, "120", 75},
		{"跨时段按两档单价", 11, "120", 90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{{Index: 0, IdlePrice: "60"}, {Index: 1, IdlePrice: tc.second}}}
			const start = "2026-05-04 10:00"
			price, _ := utils.NewChargeMode(p, 0, tc.mode, 25).Outlay(start, "2026-05-04 11:05")
			if price != tc.want {
				t.Fatalf("应收 %.2f，实际 %.2f", tc.want, price)
			}
		})
	}
}

// 同一小时内换档后应保留每档的原单价、起止时间及金额。
func TestStairDetails(t *testing.T) {
	p := utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{{Start: 0, End: 30, IdlePrice: "60"}, {Start: 30, End: 90, IdlePrice: "120"}}}
	price, items := utils.NewChargeMode(p, 0, 1, 0).Outlay("2026-05-04 10:00", "2026-05-04 11:00")
	first, second := items["2026-05-04 10"], items["2026-05-04 10:30"]
	if price != 90 || len(items) != 2 || first.Price != 30 || first.HourPrice != 60 || second.Price != 60 || second.HourPrice != 120 || first.EndDate != second.StartDate {
		t.Fatal(price, items)
	}
}

// 分钟模式反算后，用同一份乱序阶梯快照回算金额。
func TestChargeRoundTrip(t *testing.T) {
	const start = "2026-05-04 10:00"
	stairs := []utils.HourStairs{{Index: 1, IdlePrice: "120"}, {Index: 0, IdlePrice: "60"}}
	p := utils.ChargePeriodAssembly{HourStairs: stairs}
	_, end, _ := utils.NewChargeModeTransfer(p, 0, 1, 0).MoneyTransfer(70, start)
	price, _ := utils.NewChargeMode(p, 0, 1, 0).Outlay(start, end)
	if end != "2026-05-04 11:05" || price != 70 || stairs[0].Index != 1 || stairs[0].Start != 0 {
		t.Fatalf("反算至 %s，回算 %.2f，阶梯 %+v", end, price, stairs)
	}
}

// 普通与阶梯计费均只允许模式 1 反算，未知模式也不能产生可用时长。
func TestMoneyTransferMode(t *testing.T) {
	const start = "2026-05-04 23:50"
	for _, tc := range []struct {
		name  string
		rules utils.ChargePeriodAssembly
	}{
		{"普通", utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{{Start: 0, End: 24, IdlePrice: "60"}}}}},
		{"阶梯", utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{{Index: 0, IdlePrice: "60"}}}},
	} {
		for mode := int64(0); mode <= 12; mode++ {
			t.Run(fmt.Sprintf("%s/mode%d", tc.name, mode), func(t *testing.T) {
				from, end, items := utils.NewChargeModeTransfer(tc.rules, 0, mode, 25).MoneyTransfer(20, start)
				if mode == 1 {
					if from != start || end != "2026-05-05 00:10" || len(items) == 0 {
						t.Fatalf("分钟计费应跨日延长 20 分钟，实际 %s 至 %s，明细 %v", from, end, items)
					}
					return
				}
				if from != start || end != start || items != nil {
					t.Fatalf("不支持反算，实际 %s 至 %s，明细 %v", from, end, items)
				}
			})
		}
	}
}

// 普通时段跨天正算保留不足一分的金额，精度由调用方决定。
func TestMinutePricePrecision(t *testing.T) {
	rules := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{
		{Start: 0, End: 12, IdlePrice: "79.90"},
		{Start: 12, End: 24, IdlePrice: "49.90"},
	}}}
	price, _ := utils.NewChargeMode(rules, 0, 1, 0).Outlay("2026-05-03 23:50", "2026-05-04 00:10")
	const want = (49.90 + 79.90) * 10 / 60
	if math.Abs(price-want) > 1e-10 {
		t.Fatalf("应收 %.10f，实际 %.10f", want, price)
	}
}

// 未配置价格、未配置封顶和无可消费的末档都不能导致死循环或越界。
func TestChargeEmptyPeriods(t *testing.T) {
	const start = "2026-05-04 10:00"
	for _, p := range []utils.ChargePeriodAssembly{
		{}, {Holiday: &utils.ChargePeriodSetHoliday{Date: [][]string{{"05-04"}}}},
		{HourStairs: []utils.HourStairs{{Index: 0, IdlePrice: "0"}}},
	} {
		_, end, _ := utils.NewChargeModeTransfer(p, 0, 1, 0).MoneyTransfer(60, start)
		if end != start {
			t.Fatalf("无可用收费时段，得到 %s", end)
		}
	}
}

// 刚好付满封顶时，后续免费分钟应延续到该封顶时段结束。
func TestMoneyTransferCap(t *testing.T) {
	hours := []utils.CPHour{
		{Start: 0, End: 12, IdlePrice: "60", MemberPrice: "30"},
		{Start: 12, End: 14, IdlePrice: "120", MemberPrice: "60"},
		{Start: 14, End: 22, IdlePrice: "60", MemberPrice: "30"},
		{Start: 22, End: 24, IdlePrice: "120", MemberPrice: "60"},
	}
	peaks := []utils.CPHour{
		{Start: 10, End: 14, IdlePrice: "80", MemberPrice: "30"},
		{Start: 14, End: 16, IdlePrice: "60", MemberPrice: "30"},
		{Start: 22, End: 6, IdlePrice: "90", MemberPrice: "45"},
	}
	rules := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: hours, HourPeak: peaks}}
	for _, tc := range []struct {
		name, start, end string
		member           int64
		money            float64
		minutes          int64
	}{
		{"未达封顶", "2026-05-03 10:00", "2026-05-03 11:19", 0, 79, 79},
		{"恰好封顶后换价", "2026-05-03 10:00", "2026-05-03 14:00", 0, 80, 240},
		{"跨入下一封顶区间", "2026-05-03 10:00", "2026-05-03 14:01", 0, 81, 241},
		{"会员整点封顶", "2026-05-03 10:00", "2026-05-03 14:00", 1, 30, 240},
		{"相邻两个时段均封顶", "2026-05-03 10:00", "2026-05-03 16:00", 0, 140, 360},
		{"非整点跨夜封顶", "2026-05-03 23:15", "2026-05-04 06:00", 0, 90, 405},
		{"会员跨夜封顶", "2026-05-03 23:15", "2026-05-04 06:00", 1, 45, 405},
		{"封顶前用完", "2026-05-03 09:00", "2026-05-03 10:00", 0, 60, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, end, items := utils.NewChargeModeTransfer(rules, tc.member, 1, 0).MoneyTransfer(tc.money, tc.start)
			var minutes int64
			var total float64
			for _, item := range items {
				minutes += item.Duration
				total += item.Price
			}
			price, _ := utils.NewChargeMode(rules, tc.member, 1, 0).Outlay(tc.start, tc.end)
			if end != tc.end || minutes != tc.minutes || total != tc.money || price != tc.money {
				t.Fatalf("应到 %s，实际到 %s，明细 %d 分钟 %.2f 元，正算 %.2f 元", tc.end, end, minutes, total, price)
			}
		})
	}
}
