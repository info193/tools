package test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/info193/tools/utils"
)

// 同价拆成三段仍按开台起点计费，前一个周期覆盖的分钟只能抵扣一次。
func TestEqualRatePeriods(t *testing.T) {
	for _, tc := range []struct {
		name, start, end string
		hours            []utils.CPHour
	}{
		{"同日", "2026-05-03 11:45", "2026-05-03 13:10", []utils.CPHour{{Start: 0, End: 12}, {Start: 12, End: 13}, {Start: 13, End: 24}}},
		{"跨天", "2026-05-03 23:45", "2026-05-04 01:10", []utils.CPHour{{Start: 0, End: 1}, {Start: 1, End: 24}}},
	} {
		for i := range tc.hours {
			tc.hours[i].IdlePrice = "60"
		}
		rules := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: tc.hours}}
		// 使用 85 分钟，按分钟、半小时、小时、25 分钟周期分别计 85、90、120、100 分钟。
		for i, want := range []int64{85, 90, 90, 120, 120, 85, 85, 85, 85, 100, 100} {
			mode := int64(i + 1)
			t.Run(fmt.Sprintf("%s/mode%d", tc.name, mode), func(t *testing.T) {
				got, items := utils.NewChargeMode(rules, 0, mode, 25).Outlay(tc.start, tc.end)
				var minutes int64
				for _, item := range items {
					minutes += item.Duration
				}
				if got != float64(want) || minutes != want {
					t.Fatalf("每分钟 1 元，应计 %d 分钟，实际 %d 分钟 %.2f 元，明细 %+v", want, minutes, got, items)
				}
			})
		}
	}
}

// 普通和阶梯均从开台起累计周期，刚好满周期时不再进位。
func TestChargeCycleBoundary(t *testing.T) {
	const layout = "2006-01-02 15:04"
	start := time.Date(2026, 5, 3, 10, 0, 0, 0, time.Local)
	regular := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{{Start: 0, End: 24, IdlePrice: "60"}}}}
	stairs := utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{{IdlePrice: "60"}}}
	for _, mode := range []int64{10, 11} {
		for _, tc := range []struct{ minutes, want int }{
			{1, 25}, {24, 25}, {25, 25}, {26, 50}, {50, 50}, {51, 75}, {65, 75}, {85, 100},
		} {
			t.Run(fmt.Sprintf("mode%d/minutes%d", mode, tc.minutes), func(t *testing.T) {
				end := start.Add(time.Duration(tc.minutes) * time.Minute).Format(layout)
				normalPrice, _ := utils.NewChargeMode(regular, 0, mode, 25).Outlay(start.Format(layout), end)
				stairPrice, _ := utils.NewChargeMode(stairs, 0, mode, 25).Outlay(start.Format(layout), end)
				if normalPrice != float64(tc.want) || stairPrice != float64(tc.want) {
					t.Fatalf("应收 %d 元，普通 %.2f 元，阶梯 %.2f 元", tc.want, normalPrice, stairPrice)
				}
			})
		}
	}
}

// 跨时段模式按补足后的时间拆价，普通周期按每个周期起点定价。
func TestChargeCyclePriceChange(t *testing.T) {
	rules := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{
		{Start: 0, End: 12, IdlePrice: "60"}, {Start: 12, End: 24, IdlePrice: "120"},
	}}}
	for _, tc := range []struct {
		name, start, end string
		mode             int64
		want             float64
	}{
		{"周期起点定价", "11:50", "12:16", 10, 75},
		{"首周期跨时段", "11:50", "12:16", 11, 90},
		{"补足部分跨时段", "11:30", "11:56", 11, 70},
		{"半小时补足后跨时段", "11:20", "11:51", 3, 80},
		{"一小时补足后跨时段", "10:30", "11:31", 5, 150},
	} {
		t.Run(tc.name, func(t *testing.T) {
			price, _ := utils.NewChargeMode(rules, 0, tc.mode, 25).Outlay("2026-05-03 "+tc.start, "2026-05-03 "+tc.end)
			if price != tc.want {
				t.Fatalf("应收 %.2f 元，实际 %.2f 元", tc.want, price)
			}
		})
	}
}

// 零点换价，使用一个周期再加一分钟。自定义普通周期按周期起点定价，跨时段按实际单价拆分。
func TestCustomCycleRates(t *testing.T) {
	const layout = "2006-01-02 15:04"
	start := time.Date(2026, 5, 3, 23, 58, 0, 0, time.Local)
	day := &utils.ChargePeriodSetHour{Hour: []utils.CPHour{{Start: 0, End: 24, IdlePrice: "60.60", MemberPrice: "30.60"}}}
	next := []utils.CPHour{{Start: 0, End: 24, IdlePrice: "120.60", MemberPrice: "90.60"}}
	for _, tc := range []struct {
		name  string
		rules utils.ChargePeriodAssembly
	}{
		{"普通", utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{
			{Start: 0, End: 12, IdlePrice: "120.60", MemberPrice: "90.60"}, {Start: 12, End: 24, IdlePrice: "60.60", MemberPrice: "30.60"},
		}}}},
		{"星期", utils.ChargePeriodAssembly{Hour: day, Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: next}}},
		{"节日", utils.ChargePeriodAssembly{Hour: day, Holiday: &utils.ChargePeriodSetHoliday{Date: [][]string{{"05-04"}}, Hour: [][]utils.CPHour{next}}}},
	} {
		for _, member := range []int64{0, 1} {
			for _, mode := range []int64{10, 11} {
				for _, cycle := range []int64{5, 10, 15, 20, 25, 30, 45, 60} {
					t.Run(fmt.Sprintf("%s/member%d/mode%d/cycle%d", tc.name, member, mode, cycle), func(t *testing.T) {
						end := start.Add(time.Duration(cycle+1) * time.Minute)
						// 按分/分钟对照，避免测试期望值本身引入小数误差。
						before, after := int64(101), int64(201)
						if member == 1 {
							before, after = 51, 151
						}
						first := cycle
						if mode == 11 {
							first = 2
						}
						want := float64(first*before+(2*cycle-first)*after) / 100
						got, _ := utils.NewChargeMode(tc.rules, member, mode, cycle).Outlay(start.Format(layout), end.Format(layout))
						if math.Abs(got-want) > 1e-9 {
							t.Fatalf("应收 %.2f 元，实际 %.2f 元", want, got)
						}
					})
				}
			}
		}
	}
}

// 补足的分钟落在下一个封顶时段时，两个时段独立封顶。
func TestChargeCycleCaps(t *testing.T) {
	rules := utils.ChargePeriodAssembly{Hour: &utils.ChargePeriodSetHour{
		Hour:     []utils.CPHour{{Start: 0, End: 24, IdlePrice: "60"}},
		HourPeak: []utils.CPHour{{Start: 11, End: 12, IdlePrice: "5"}, {Start: 12, End: 13, IdlePrice: "100"}},
	}}
	for _, tc := range []struct {
		mode int64
		want float64
	}{
		{3, 25}, {5, 55}, {11, 45},
	} {
		t.Run(fmt.Sprintf("mode%d", tc.mode), func(t *testing.T) {
			price, items := utils.NewChargeMode(rules, 0, tc.mode, 25).Outlay("2026-05-04 11:50", "2026-05-04 12:16")
			before, after := items["2026-05-04 11"], items["2026-05-04 12"]
			if price != tc.want || before.HourPeakPrice != 5 || after.Price != tc.want-5 {
				t.Fatalf("应收 %.2f 元，实际 %.2f 元，明细 %+v", tc.want, price, items)
			}
		})
	}
}

// 周一夜场延续到周二凌晨，按小时拆封顶明细时仍沿用夜场配置。
func TestChargeCycleOvernight(t *testing.T) {
	rules := utils.ChargePeriodAssembly{
		Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{{Start: 0, End: 24, IdlePrice: "120"}}},
		Week: &utils.ChargePeriodSetWeek{
			Week:     []int64{1},
			Hour:     []utils.CPHour{{Start: 22, End: 6, IdlePrice: "60"}},
			HourPeak: []utils.CPHour{{Start: 22, End: 6, IdlePrice: "45"}},
		},
	}
	price, items := utils.NewChargeMode(rules, 0, 11, 25).Outlay("2026-05-04 23:50", "2026-05-05 00:16")
	if price != 45 || items["2026-05-05 00"].HourPrice != 60 {
		t.Fatalf("周一夜场应收 45 元，实际 %.2f 元，明细 %+v", price, items)
	}
}
