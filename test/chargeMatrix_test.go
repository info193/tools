package test

import (
	"fmt"
	"testing"
	"time"

	"github.com/info193/tools/utils"
)

// 以周一零点为基准，逐分钟对照跨日应收和明细总时长。
func TestMidnightDayRates(t *testing.T) {
	const layout = "2006-01-02 15:04"
	midnight := time.Date(2025, 12, 1, 0, 0, 0, 0, time.Local)
	rules := utils.ChargePeriodAssembly{
		Hour: &utils.ChargePeriodSetHour{Hour: []utils.CPHour{
			{Start: 0, End: 8, IdlePrice: "120", MemberPrice: "60"},
			{Start: 8, End: 24, IdlePrice: "60", MemberPrice: "60"},
		}},
		Week: &utils.ChargePeriodSetWeek{Week: []int64{1}, Hour: []utils.CPHour{
			{Start: 0, End: 12, IdlePrice: "180", MemberPrice: "120"},
			{Start: 12, End: 24, IdlePrice: "120", MemberPrice: "120"},
		}},
	}
	starts := []int{-1441, -1440, -1439, -961, -960, -959, -302, -61, -60, -59, -30, -20, -2, -1, 0}
	ends := []int{0, 1, 2, 10, 20, 30, 40, 60, 61, 479, 480, 481, 719, 720, 721, 1439, 1440, 1441}
	for _, member := range []int64{0, 1} {
		for _, from := range starts {
			start := midnight.Add(time.Duration(from) * time.Minute)
			for _, to := range ends {
				t.Run(fmt.Sprintf("member%d/from%d/to%d", member, from, to), func(t *testing.T) {
					end := midnight.Add(time.Duration(to) * time.Minute)
					// 单价均为整数元每分钟，直接累加，独立于计费方法的时段拆分。
					want := 0
					for at := start; at.Before(end); at = at.Add(time.Minute) {
						switch {
						case at.Weekday() == time.Monday && member == 0 && at.Hour() < 12:
							want += 3
						case at.Weekday() == time.Monday || (member == 0 && at.Hour() < 8):
							want += 2
						default:
							want++
						}
					}
					price, details := utils.NewChargeMode(rules, member, 1, 0).Outlay(start.Format(layout), end.Format(layout))
					var minutes int64
					for _, item := range details {
						minutes += item.Duration
					}
					if price != float64(want) || minutes != int64(to-from) {
						t.Fatalf("%s 至 %s，应计 %d 分钟 %d 元，实际 %d 分钟 %.2f 元", start.Format(layout), end.Format(layout), to-from, want, minutes, price)
					}
				})
			}
		}
	}
}

// 仅配置前一天晚间的价格时，未覆盖的次日凌晨不应收费。
func TestMidnightGap(t *testing.T) {
	night := &utils.ChargePeriodSetHour{Hour: []utils.CPHour{{Start: 18, End: 24, IdlePrice: "60"}}}
	for _, tc := range []struct {
		name string
		hour *utils.ChargePeriodSetHour
		want float64
	}{
		{"没有收费时段", nil, 0},
		{"次日没有收费时段", night, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rules := utils.ChargePeriodAssembly{Hour: tc.hour}
			price, _ := utils.NewChargeMode(rules, 0, 1, 0).Outlay("2025-11-30 23:00", "2025-12-01 00:20")
			if price != tc.want {
				t.Fatalf("应收 %.2f 元，实际 %.2f 元", tc.want, price)
			}
		})
	}
}

// 以三档固定分价逐分钟核算，避免正算和反算同时出错却互相吻合。
func expectedStairCharge(mode, member int64, minutes int) (int, float64) {
	billed := minutes
	switch mode {
	case 2, 3:
		billed = (minutes + 29) / 30 * 30
	case 4, 5:
		billed = (minutes + 59) / 60 * 60
	case 6, 7:
		if minutes < 30 {
			billed = 30
		}
	case 8, 9:
		if minutes < 60 {
			billed = 60
		}
	case 10, 11:
		billed = (minutes + 24) / 25 * 25
	}

	rates := [2][3]int{{4990, 10000, 3880}, {3120, 5980, 2660}}
	weighted := 0
	for minute := 0; minute < billed; minute++ {
		at := minute
		if mode == 10 {
			// 非跨时段的 25 分钟周期按周期起点定价。
			at = minute / 25 * 25
		}
		tier := at / 60
		if tier > 2 {
			tier = 2
		}
		weighted += rates[member][tier]
	}
	return billed, float64(weighted/60) / 100
}

// 11 种模式均核对阶梯应收，仅分钟模式反算结束时间并回算金额。
func TestTierRoundTrips(t *testing.T) {
	const layout = "2006-01-02 15:04"
	at := time.Date(2026, 4, 30, 23, 40, 0, 0, time.Local)
	start := at.Format(layout)
	rules := utils.ChargePeriodAssembly{HourStairs: []utils.HourStairs{
		{Index: 0, IdlePrice: "49.90", MemberPrice: "31.20"},
		{Index: 1, IdlePrice: "100.00", MemberPrice: "59.80"},
		{Index: 2, IdlePrice: "38.80", MemberPrice: "26.60"},
	}}
	durations := []int{1, 2, 24, 25, 26, 29, 30, 31, 59, 60, 61, 64, 65, 74, 75, 76, 119, 120, 121, 125, 135, 181, 1000}
	for mode := int64(1); mode <= 11; mode++ {
		for _, member := range []int64{0, 1} {
			for _, minutes := range durations {
				t.Run(fmt.Sprintf("mode%d/member%d/minutes%d", mode, member, minutes), func(t *testing.T) {
					billed, want := expectedStairCharge(mode, member, minutes)
					wantEnd := at.Add(time.Duration(billed) * time.Minute).Format(layout)
					charge := utils.NewChargeMode(rules, member, mode, 25)
					price, _ := charge.Outlay(start, at.Add(time.Duration(minutes)*time.Minute).Format(layout))
					if price != want {
						t.Fatalf("应收 %.2f 元，实际 %.2f 元", want, price)
					}
					if mode != 1 {
						return
					}
					_, end, _ := utils.NewChargeModeTransfer(rules, member, mode, 0).MoneyTransfer(want, start)
					roundTrip, _ := charge.Outlay(start, end)
					if end != wantEnd || roundTrip != want {
						t.Fatalf("应收 %.2f 元，可用至 %s，实际 %.2f 元，反算至 %s，回算 %.2f 元", want, wantEnd, price, end, roundTrip)
					}
				})
			}
		}
	}
}
