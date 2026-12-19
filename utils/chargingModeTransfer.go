package utils

import (
	"fmt"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

type ChargingTransfer struct {
	//periods map[int64]ChargePeriod
	periods      ChargePeriodAssembly
	member       int64 // 是否是会员 0否  1是
	chargingMode int64 // 计费方式
	cycleMinute  int64 // 计费周期
}

type PeriodList struct {
	StartTime      string  `json:"start_time"`
	EndTime        string  `json:"end_time"`
	Index          int     `json:"index"`
	Duration       int64   `json:"duration"`
	Start          string  `json:"start"`
	End            string  `json:"end"`
	Price          float64 `json:"price"`
	TotalPrice     float64 `json:"total_price"`
	HourTotalMoney float64 `json:"hour_total_price"`
}
type PeriodChild struct {
	Hour     []CPHour
	HourPeak []CPHour
}

func NewChargeModeTransfer(periods ChargePeriodAssembly, member int64, chargingMode int64, cycleMinute int64) *ChargingTransfer {
	return &ChargingTransfer{periods: periods, member: member, chargingMode: chargingMode, cycleMinute: cycleMinute}
}

//func (l *ChargingTransfer) computePeak(hourPeriodList map[string]HourPeriodList) (float64, map[string]HourPeriodList) {
//	dateSlice := make([]string, 0)
//	dateSlicePrice := make(map[string]float64, 0)
//	//dateSliceDate := make(map[string]int64, 0)
//	for date, val := range hourPeriodList {
//		dateSlice = append(dateSlice, date)
//		dateSlicePrice[date] = val.Price
//	}
//	sort.Strings(dateSlice)
//	dateAccrual := make(map[string]map[int]float64, 0)
//	for _, date := range dateSlice {
//		isOk := 0
//		currentTime, _ := time.ParseInLocation("2006-01-02 15", date, time.Local)
//		period := int64(currentTime.Hour())
//		dateKey := currentTime.Format("2006-01-02")
//		dateTimeKey := currentTime.Format("2006-01-02 15")
//		if _, ok := dateAccrual[dateKey]; !ok {
//			dateAccrual[dateKey] = make(map[int]float64)
//		}
//		// 节假日
//		if l.periods.Holiday != nil && isOk == 0 {
//			startDate := currentTime.Format("01-02")
//			for _, value := range l.periods.Holiday.Date {
//				if ContainsSliceString(value, startDate) {
//					for index, val := range value {
//						if val == startDate {
//							if len(l.periods.Holiday.HourPeak[index]) >= 1 {
//								for _, v := range l.periods.Holiday.HourPeak[index] {
//									var peakPrice float64
//									peakPrice, _ = strconv.ParseFloat(v.IdlePrice, 10)
//									if l.member == 1 {
//										peakPrice, _ = strconv.ParseFloat(v.MemberPrice, 10)
//									}
//									// 跨日
//									if v.Start > v.End {
//										if v.Start <= period && v.End < period || v.Start > period && v.End > period {
//											//dateAccrual[dateKey][index] += dateSlicePrice[date]
//											//if _, ok := dateDeduct[dateKey][index]; !ok {
//											//	dateDeduct[dateKey][index] = peakPrice
//											//}
//											if _, ok := dateAccrual[dateKey][index]; !ok {
//												if dateSlicePrice[dateTimeKey] >= peakPrice {
//													dateSlicePrice[dateTimeKey] = peakPrice
//													dateAccrual[dateKey][index] += peakPrice
//												} else {
//													dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//												}
//											} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//												if daVal >= peakPrice {
//													dateSlicePrice[dateTimeKey] = 0
//												} else {
//													surplusPeak := (peakPrice - daVal)
//													dateAccrual[dateKey][index] += surplusPeak
//													if dateSlicePrice[date] > surplusPeak {
//														dateSlicePrice[date] = surplusPeak
//													}
//												}
//											}
//											//if dateDeduct[dateKey][index] < dateAccrual[dateKey][index] {
//											//	dateSlicePrice[dateTimeKey] = 0
//											//	//fmt.Println(dateTimeKey, "至为0")
//											//}
//											isOk = 1
//										}
//									}
//									// 当日
//									if v.Start < v.End && v.Start <= period && v.End > period {
//										//dateAccrual[dateKey][index] += dateSlicePrice[date]
//										//if _, ok := dateDeduct[dateKey][index]; !ok {
//										//	dateDeduct[dateKey][index] = peakPrice
//										//}
//										if _, ok := dateAccrual[dateKey][index]; !ok {
//											if dateSlicePrice[dateTimeKey] >= peakPrice {
//												dateSlicePrice[dateTimeKey] = peakPrice
//												dateAccrual[dateKey][index] += peakPrice
//											} else {
//												dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//											}
//										} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//											if daVal >= peakPrice {
//												dateSlicePrice[dateTimeKey] = 0
//											} else {
//												surplusPeak := (peakPrice - daVal)
//												dateAccrual[dateKey][index] += surplusPeak
//												if dateSlicePrice[date] > surplusPeak {
//													dateSlicePrice[date] = surplusPeak
//												}
//											}
//										}
//										//if dateDeduct[dateKey][index] < dateAccrual[dateKey][index] {
//										//	//fmt.Println(dateTimeKey, "至为0")
//										//	dateSlicePrice[dateTimeKey] = 0
//										//}
//										isOk = 1
//									}
//								}
//							}
//						}
//					}
//					continue
//				}
//			}
//		}
//		//星期
//		if l.periods.Week != nil && isOk == 0 {
//			startDay := int64(currentTime.Weekday())
//			if startDay == 0 {
//				startDay = 7
//			}
//			if ContainsSliceInt64(l.periods.Week.Week, startDay) {
//				if len(l.periods.Week.HourPeak) >= 1 {
//					for index, v := range l.periods.Week.HourPeak {
//						var peakPrice float64
//						peakPrice, _ = strconv.ParseFloat(v.IdlePrice, 10)
//						if l.member == 1 {
//							peakPrice, _ = strconv.ParseFloat(v.MemberPrice, 10)
//						}
//						// 跨日
//						if v.Start > v.End {
//							if v.Start <= period && v.End < period || v.Start > period && v.End > period {
//								//dateAccrual[dateKey][index] += dateSlicePrice[date]
//								//if _, ok := dateDeduct[dateKey][index]; !ok {
//								//	dateDeduct[dateKey][index] = peakPrice
//								//}
//
//								if _, ok := dateAccrual[dateKey][index]; !ok {
//									if dateSlicePrice[dateTimeKey] >= peakPrice {
//										dateSlicePrice[dateTimeKey] = peakPrice
//										dateAccrual[dateKey][index] += peakPrice
//									} else {
//										dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//									}
//								} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//									if daVal >= peakPrice {
//										dateSlicePrice[dateTimeKey] = 0
//									} else {
//										surplusPeak := (peakPrice - daVal)
//										dateAccrual[dateKey][index] += surplusPeak
//										if dateSlicePrice[date] > surplusPeak {
//											dateSlicePrice[date] = surplusPeak
//										}
//									}
//								}
//
//								isOk = 1
//							}
//						}
//						// 当日
//						if v.Start < v.End && v.Start <= period && v.End > period {
//							//dateAccrual[dateKey][index] += dateSlicePrice[date]
//							//if _, ok := dateDeduct[dateKey][index]; !ok {
//							//	dateDeduct[dateKey][index] = peakPrice
//							//}
//
//							if _, ok := dateAccrual[dateKey][index]; !ok {
//								if dateSlicePrice[dateTimeKey] >= peakPrice {
//									dateSlicePrice[dateTimeKey] = peakPrice
//									dateAccrual[dateKey][index] += peakPrice
//								} else {
//									dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//								}
//							} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//								if daVal >= peakPrice {
//									dateSlicePrice[dateTimeKey] = 0
//								} else {
//									surplusPeak := (peakPrice - daVal)
//									dateAccrual[dateKey][index] += surplusPeak
//									if dateSlicePrice[date] > surplusPeak {
//										dateSlicePrice[date] = surplusPeak
//									}
//								}
//							}
//							isOk = 1
//						}
//					}
//				}
//			}
//			//fmt.Println(tempStartTime.Format(time.DateTime), "开始时间存在星期")
//			//fmt.Println("星期在范围内", tempCurrentTime.Format(time.DateTime))
//		}
//		// 小时
//		if l.periods.Hour != nil && isOk == 0 {
//			startDay := int64(currentTime.Weekday())
//			if startDay == 0 {
//				startDay = 7
//			}
//			if len(l.periods.Hour.HourPeak) >= 1 {
//				for index, v := range l.periods.Hour.HourPeak {
//
//					var peakPrice float64
//					peakPrice, _ = strconv.ParseFloat(v.IdlePrice, 10)
//					if l.member == 1 {
//						peakPrice, _ = strconv.ParseFloat(v.MemberPrice, 10)
//					}
//					// 跨日
//					if v.Start > v.End {
//						if v.Start <= period && v.End < period || v.Start > period && v.End > period {
//							if _, ok := dateAccrual[dateKey][index]; !ok {
//								if dateSlicePrice[dateTimeKey] >= peakPrice {
//									dateSlicePrice[dateTimeKey] = peakPrice
//									dateAccrual[dateKey][index] += peakPrice
//								} else {
//									dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//								}
//							} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//								if daVal >= peakPrice {
//									dateSlicePrice[dateTimeKey] = 0
//								} else {
//									surplusPeak := (peakPrice - daVal)
//									dateAccrual[dateKey][index] += surplusPeak
//									if dateSlicePrice[date] > surplusPeak {
//										dateSlicePrice[date] = surplusPeak
//									}
//								}
//							}
//							//if dateDeduct[dateKey][index] < dateAccrual[dateKey][index] {
//							//	dateSlicePrice[dateTimeKey] = 0
//							//	//fmt.Println(dateTimeKey, "至为0")
//							//}
//						}
//					}
//					// 当日
//					if v.Start < v.End && v.Start <= period && v.End > period {
//						//dateAccrual[dateKey][index] += dateSlicePrice[date]
//						//if _, ok := dateDeduct[dateKey][index]; !ok {
//						//	dateDeduct[dateKey][index] = peakPrice
//						//}
//						if _, ok := dateAccrual[dateKey][index]; !ok {
//							if dateSlicePrice[dateTimeKey] >= peakPrice {
//								dateSlicePrice[dateTimeKey] = peakPrice
//								dateAccrual[dateKey][index] += peakPrice
//							} else {
//								dateAccrual[dateKey][index] += dateSlicePrice[dateTimeKey]
//							}
//						} else if daVal, ok := dateAccrual[dateKey][index]; ok {
//							if daVal >= peakPrice {
//								dateSlicePrice[dateTimeKey] = 0
//							} else {
//								surplusPeak := (peakPrice - daVal)
//								dateAccrual[dateKey][index] += surplusPeak
//								if dateSlicePrice[date] > surplusPeak {
//									dateSlicePrice[date] = surplusPeak
//								}
//							}
//						}
//						//if dateDeduct[dateKey][index] < dateAccrual[dateKey][index] {
//						//	dateSlicePrice[dateTimeKey] = 0
//						//	//fmt.Println(dateTimeKey, "至为0")
//						//}
//					}
//				}
//			}
//		}
//	}
//
//	for date, val := range hourPeriodList {
//		tempVal := val
//		if valPrice, ok := dateSlicePrice[date]; ok {
//			if valPrice != tempVal.Price {
//				if vm, oks := hourPeriodList[date]; oks {
//					vm.HourPeak = 1
//					vm.HourPeakPrice = valPrice
//					hourPeriodList[date] = vm
//				}
//			}
//		}
//	}
//	var price float64
//	for _, value := range dateSlicePrice {
//		tempValuePrice := value
//		price += tempValuePrice
//	}
//	//系统提示词：按什么方法什么方式做什么事情
//	return price, hourPeriodList
//}

// 旧计费方式沿用同一套节假日、星期和普通时段优先顺序。
func (l *ChargingTransfer) sortPeriods(currentDate time.Time) *PeriodChild {
	return l.periods.dailyPeriods(currentDate)
}

func (l *ChargingTransfer) moneyTransferMinuteTime(money float64, startDate string) (string, string, []*PeriodList) {
	currentTime, _ := time.ParseInLocation("2006-01-02 15:04", startDate, time.Local)
	var lastEndTime time.Time
	totalMoney := money
	periodList := make([]*PeriodList, 0)
	lastEndTime = currentTime
	// 将 map 的键放入切片
	for {
		if totalMoney <= 0 {
			//fmt.Println("跳出循环")
			break
		}
		periods := l.sortPeriods(lastEndTime)

		var periodEndTime time.Time
		var duration time.Duration
		for index, period := range periods.Hour {
			var hourTotalMoney float64
			endStr := fmt.Sprintf("%v:00", period.End)
			if period.End < 10 {
				endStr = fmt.Sprintf("0%v:00", period.End)
			}
			startStr := fmt.Sprintf("%v:00", period.Start)
			if period.Start < 10 {
				startStr = fmt.Sprintf("0%v:00", period.Start)
			}
			var tempPrice float64
			tempPrice, _ = strconv.ParseFloat(period.IdlePrice, 10)
			if l.member == 1 {
				tempPrice, _ = strconv.ParseFloat(period.MemberPrice, 10)
			}
			//for _, index := range periods {
			//	period := l.periods[int64(index)]
			//}
			//for id, period := range l.periods {
			//	fmt.Println("~~~~~~~~~~~~~~", id, period.Start, period.End)
			var minutePrice float64
			var totalMinute int64
			if totalMoney <= 0 {
				continue
			}
			if currentTime.Format("15:04") == endStr {
				//fmt.Println("跳过本次日期", currentTime.Format(time.DateTime), period.End, period.Start)
				continue
			}
			minutePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(60)).Float64()
			totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Ceil().IntPart()

			tempTotalMinute, _ := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Float64()
			tempTotalMinuteWhole := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			subTotalMinute, _ := decimal.NewFromFloat(tempTotalMinute).Sub(decimal.NewFromInt(tempTotalMinuteWhole)).Float64()
			// 判断 如果小于1分钟价格则不取整
			if subTotalMinute < 0.001 {
				totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			}

			// 跨日
			if startStr > endStr {
				tempCurrentTime := currentTime
				//fmt.Println("===========1111", currentTime.Format(time.DateTime), currentTime.Format("15:04"), period.End, period.Start)
				if currentTime.Format("15:04") >= startStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v %v", time.Unix(currentTime.Unix()+86400, 0).Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr && endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(86400*time.Second).Format("2006-01-02")), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
				if totalMinute < durationMinute {
					currentTime = currentTime.Add(time.Duration(totalMinute) * time.Minute)
					lastEndTime = currentTime
					hourTotalMoney += totalMoney
					totalMoney = 0
				} else {
					currentTime = periodEndTime
					lastEndTime = currentTime
					surplusMoney, _ := decimal.NewFromInt(durationMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
					totalMoney -= surplusMoney
					hourTotalMoney += surplusMoney
				}
				Tduration := decimal.NewFromFloat(lastEndTime.Sub(tempCurrentTime).Minutes()).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
				continue
			}
			// 当日
			if startStr < endStr && currentTime.Format("15:04") >= startStr && currentTime.Format("15:04") < endStr {
				periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
				if endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(time.Second*86400).Format("2006-01-02")), time.Local)
				}
				duration = periodEndTime.Sub(currentTime)

				durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
				tempCurrentTime := currentTime
				if totalMinute < durationMinute {
					currentTime = currentTime.Add(time.Duration(totalMinute) * time.Minute)
					lastEndTime = currentTime
					hourTotalMoney += totalMoney
					totalMoney = 0
				} else {
					currentTime = periodEndTime
					lastEndTime = currentTime
					surplusMoney, _ := decimal.NewFromInt(durationMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
					totalMoney -= surplusMoney
					hourTotalMoney += surplusMoney
				}
				//fmt.Println(lastEndTime.Format(time.DateTime))
				Tduration := decimal.NewFromFloat(lastEndTime.Sub(tempCurrentTime).Minutes()).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
				//fmt.Println("当日")
			}
		}
	}
	//tempStartDate,_:= time.ParseInLocation("2006-01-02 15:04",startDate,time.Local)
	//for {
	//	if tempStartDate.Unix()>=lastEndTime.Unix() {
	//		break
	//	}
	//
	//
	//}

	//fmt.Println("结果：", startDate, lastEndTime.Format(time.DateTime), hourPeriodLists)
	return startDate, lastEndTime.Format("2006-01-02 15:04"), periodList
}

// 获取金额转时长，每小时价格及时段
func (l *ChargingTransfer) moneyTransferHourPeriodList(periodList []*PeriodList) map[string]HourPeriodList {
	hourPeriodLists := make(map[string]HourPeriodList, 0)
	for _, value := range periodList {
		tempTransferStartTime, _ := time.ParseInLocation("2006-01-02 15:04", value.StartTime, time.Local)
		transferEndTime, _ := time.ParseInLocation("2006-01-02 15:04", value.EndTime, time.Local)
		var transferPrice float64
		transferPrice = value.HourTotalMoney
		for {
			if tempTransferStartTime.Unix() >= transferEndTime.Unix() {
				break
			}
			if tempTransferStartTime.Format("04") != "00" {
				tempSplitTime, _ := time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v:00", tempTransferStartTime.Add(60*time.Minute).Format("2006-01-02 15")), time.Local)
				totalMaxMinute := decimal.NewFromFloat(tempSplitTime.Sub(tempTransferStartTime).Minutes()).IntPart()
				if totalMaxMinute == value.Duration {
					hourPeriodLists[tempTransferStartTime.Format("2006-01-02 15")] = HourPeriodList{
						StartDate: tempTransferStartTime.Format("2006-01-02 15:04"),
						EndDate:   tempTransferStartTime.Add(time.Duration(value.Duration) * time.Minute).Format("2006-01-02 15:04"),
						Duration:  value.Duration,
						HourPrice: transferPrice,
						Price:     value.Price,
					}
					tempTransferStartTime = tempTransferStartTime.Add(time.Duration(value.Duration) * time.Minute)
					continue
				}
				if totalMaxMinute < 60 {
					minutePrice, _ := decimal.NewFromFloat(value.Price).Div(decimal.NewFromInt(60)).Float64()
					splitMoney, _ := decimal.NewFromFloat(minutePrice).Mul(decimal.NewFromInt(totalMaxMinute)).Float64()
					hourPeriodLists[tempTransferStartTime.Format("2006-01-02 15")] = HourPeriodList{
						StartDate: tempTransferStartTime.Format("2006-01-02 15:04"),
						EndDate:   tempTransferStartTime.Add(time.Duration(totalMaxMinute) * time.Minute).Format("2006-01-02 15:04"),
						Duration:  totalMaxMinute,
						HourPrice: splitMoney,
						Price:     value.Price,
					}
					transferPrice -= splitMoney
					tempTransferStartTime = tempTransferStartTime.Add(time.Duration(totalMaxMinute) * time.Minute)
					continue
				}

			}
			nextTransferStartTime := tempTransferStartTime.Add(60 * time.Minute)
			if nextTransferStartTime.Unix() > transferEndTime.Unix() {
				tempMinute := decimal.NewFromFloat(transferEndTime.Sub(tempTransferStartTime).Minutes()).IntPart()
				hourPeriodLists[tempTransferStartTime.Format("2006-01-02 15")] = HourPeriodList{
					StartDate: tempTransferStartTime.Format("2006-01-02 15:04"),
					EndDate:   transferEndTime.Format("2006-01-02 15:04"),
					Duration:  tempMinute,
					HourPrice: transferPrice,
					Price:     value.Price,
				}
				//fmt.Println("==", tempTransferStartTime.Format(time.DateTime), transferEndTime.Format(time.DateTime), transferPrice)
				transferPrice = 0
			} else {
				//fmt.Println(tempTransferStartTime.Format(time.DateTime), nextTransferStartTime.Format(time.DateTime), transferPrice, value.Price)
				tempMinute := decimal.NewFromFloat(nextTransferStartTime.Sub(tempTransferStartTime).Minutes()).IntPart()
				hourPeriodLists[tempTransferStartTime.Format("2006-01-02 15")] = HourPeriodList{
					StartDate: tempTransferStartTime.Format("2006-01-02 15:04"),
					EndDate:   nextTransferStartTime.Format("2006-01-02 15:04"),
					Duration:  tempMinute,
					HourPrice: value.Price,
					Price:     value.Price,
				}
				transferPrice -= value.Price
			}
			tempTransferStartTime = nextTransferStartTime
		}
	}
	return hourPeriodLists
}

// 金额算出会有误差，具体以结束计算为准(半小时)[不足半小时或跨时段，剩余金额则按分钟计算]
func (l *ChargingTransfer) moneyTransferHalfHourTime(money float64, startDate string) (string, string, []*PeriodList) {
	currentTime, _ := time.ParseInLocation("2006-01-02 15:04", startDate, time.Local)
	var lastEndTime time.Time
	periodList := make([]*PeriodList, 0)
	//periods := l.sortPeriods()
	totalMoney := money
	lastEndTime = currentTime
	for {
		if totalMoney <= 0 {
			break
		}
		periods := l.sortPeriods(lastEndTime)
		var periodEndTime time.Time
		var duration time.Duration

		for index, period := range periods.Hour {
			var hourTotalMoney float64
			endStr := fmt.Sprintf("%v:00", period.End)
			if period.End < 10 {
				endStr = fmt.Sprintf("0%v:00", period.End)
			}
			startStr := fmt.Sprintf("%v:00", period.Start)
			if period.Start < 10 {
				startStr = fmt.Sprintf("0%v:00", period.Start)
			}
			var tempPrice float64
			tempPrice, _ = strconv.ParseFloat(period.IdlePrice, 10)
			if l.member == 1 {
				tempPrice, _ = strconv.ParseFloat(period.MemberPrice, 10)
			}
			var minutePrice float64
			var totalMinute int64
			if totalMoney <= 0 {
				continue
			}
			if currentTime.Format("15:04") == endStr {
				//fmt.Println("跳过本次日期", currentTime.Format(time.DateTime), period.End, period.Start)
				continue
			}
			tempCurrentTime := currentTime
			minutePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(60)).Float64()
			totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Ceil().IntPart()
			halfHourPrice, _ := decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(2)).Float64()

			tempTotalMinute, _ := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Float64()
			tempTotalMinuteWhole := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			subTotalMinute, _ := decimal.NewFromFloat(tempTotalMinute).Sub(decimal.NewFromInt(tempTotalMinuteWhole)).Float64()
			// 判断 如果小于1分钟价格则不取整
			if subTotalMinute < 0.001 {
				totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			}

			// 跨日
			if startStr > endStr {
				if currentTime.Format("15:04") >= startStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v %v", time.Unix(currentTime.Unix()+86400, 0).Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr && endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(86400*time.Second).Format("2006-01-02")), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			// 当日
			if startStr < endStr && currentTime.Format("15:04") >= startStr && currentTime.Format("15:04") < endStr {
				periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
				if endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(time.Second*86400).Format("2006-01-02")), time.Local)
				}
				duration = periodEndTime.Sub(currentTime)
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
			if durationMinute >= 1 {
				haltHour := decimal.NewFromInt(durationMinute).Div(decimal.NewFromInt(30)).Ceil().IntPart()
				maxMinute := decimal.NewFromInt(haltHour).Mul(decimal.NewFromInt(30)).IntPart()
				subMinute := decimal.NewFromInt(maxMinute).Sub(decimal.NewFromInt(durationMinute)).IntPart()
				surplusMinute := decimal.NewFromInt(30).Sub(decimal.NewFromInt(subMinute)).IntPart()
				surplusMoney, _ := decimal.NewFromInt(haltHour - 1).Mul(decimal.NewFromFloat(halfHourPrice)).Float64()
				surplusMinuteMoney, _ := decimal.NewFromInt(surplusMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
				surplusMoney, _ = decimal.NewFromFloat(surplusMoney).Add(decimal.NewFromFloat(surplusMinuteMoney)).Float64()
				totalMoney -= surplusMoney
				hourTotalMoney += surplusMoney
				// 小于0.001元，强制至为0元,因为已不足按1元一小时，每分钟价格
				if totalMoney < 0.001 {
					hourTotalMoney += totalMoney
					totalMoney = 0
				}

				Tduration := decimal.NewFromInt(durationMinute).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
			}
		}
	}

	//hourPeriodLists := l.moneyTransferHourPeriodList(periodList)
	//fmt.Println(hourPeriodLists)
	return startDate, lastEndTime.Format("2006-01-02 15:04"), periodList
}

// 金额算出会有误差，具体以结束计算为准(一小时)[不足一小时或跨时段，剩余金额则按分钟计算]
func (l *ChargingTransfer) moneyTransferHourTime(money float64, startDate string) (string, string, []*PeriodList) {
	currentTime, _ := time.ParseInLocation("2006-01-02 15:04", startDate, time.Local)
	var lastEndTime time.Time
	periodList := make([]*PeriodList, 0)
	//periods := l.sortPeriods()
	totalMoney := money
	lastEndTime = currentTime
	for {
		if totalMoney <= 0 {
			break
		}
		periods := l.sortPeriods(lastEndTime)

		var periodEndTime time.Time
		var duration time.Duration
		for index, period := range periods.Hour {
			var hourTotalMoney float64
			endStr := fmt.Sprintf("%v:00", period.End)
			if period.End < 10 {
				endStr = fmt.Sprintf("0%v:00", period.End)
			}
			startStr := fmt.Sprintf("%v:00", period.Start)
			if period.Start < 10 {
				startStr = fmt.Sprintf("0%v:00", period.Start)
			}
			var tempPrice float64
			tempPrice, _ = strconv.ParseFloat(period.IdlePrice, 10)
			if l.member == 1 {
				tempPrice, _ = strconv.ParseFloat(period.MemberPrice, 10)
			}

			//for _, index := range periods {
			//	period := l.periods[int64(index)]
			var minutePrice float64
			var totalMinute int64
			if totalMoney <= 0 {
				continue
			}
			if currentTime.Format("15:04") == endStr {
				//fmt.Println("跳过本次日期", currentTime.Format(time.DateTime), period.End, period.Start)
				continue
			}

			tempCurrentTime := currentTime
			minutePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(60)).Float64()
			totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Ceil().IntPart()

			tempTotalMinute, _ := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Float64()
			tempTotalMinuteWhole := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			subTotalMinute, _ := decimal.NewFromFloat(tempTotalMinute).Sub(decimal.NewFromInt(tempTotalMinuteWhole)).Float64()
			// 判断 如果小于1分钟价格则不取整
			if subTotalMinute < 0.001 {
				totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			}

			// 跨日
			if startStr > endStr {
				if currentTime.Format("15:04") >= startStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v %v", time.Unix(currentTime.Unix()+86400, 0).Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr && endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(86400*time.Second).Format("2006-01-02")), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}

				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			// 当日
			if startStr < endStr && currentTime.Format("15:04") >= startStr && currentTime.Format("15:04") < endStr {
				periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
				if endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(time.Second*86400).Format("2006-01-02")), time.Local)
				}
				duration = periodEndTime.Sub(currentTime)
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
			if durationMinute >= 1 {
				haltHour := decimal.NewFromInt(durationMinute).Div(decimal.NewFromInt(60)).Ceil().IntPart()
				maxMinute := decimal.NewFromInt(haltHour).Mul(decimal.NewFromInt(60)).IntPart()
				subMinute := decimal.NewFromInt(maxMinute).Sub(decimal.NewFromInt(durationMinute)).IntPart()
				surplusMinute := decimal.NewFromInt(60).Sub(decimal.NewFromInt(subMinute)).IntPart()
				surplusMoney, _ := decimal.NewFromInt(haltHour - 1).Mul(decimal.NewFromFloat(tempPrice)).Float64()
				surplusMinuteMoney, _ := decimal.NewFromInt(surplusMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
				surplusMoney, _ = decimal.NewFromFloat(surplusMoney).Add(decimal.NewFromFloat(surplusMinuteMoney)).Float64()
				totalMoney -= surplusMoney
				hourTotalMoney += surplusMoney
				// 小于0.001元，强制至为0元,因为已不足按1元一小时，每分钟价格
				if totalMoney < 0.001 {
					hourTotalMoney += totalMoney
					totalMoney = 0
				}

				Tduration := decimal.NewFromInt(durationMinute).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
			}
		}
	}
	//hourPeriodLists := l.moneyTransferHourPeriodList(periodList)
	//fmt.Println(hourPeriodLists)
	return startDate, lastEndTime.Format("2006-01-02 15:04"), periodList
}

// 金额算出会有误差，具体以结束计算为准(半小时\一小时)[不足半小时\一小时或跨时段，剩余金额则按分钟计算]
func (l *ChargingTransfer) moneyTransferHalfOrHourAndMinuteTime(money float64, startDate string) (string, string, []*PeriodList) {
	currentTime, _ := time.ParseInLocation("2006-01-02 15:04", startDate, time.Local)
	var lastEndTime time.Time
	periodList := make([]*PeriodList, 0)
	//periods := l.sortPeriods()
	totalMoney := money
	lastEndTime = currentTime
	for {
		if totalMoney <= 0 {
			break
		}
		periods := l.sortPeriods(lastEndTime)

		var periodEndTime time.Time
		var duration time.Duration

		for index, period := range periods.Hour {
			var hourTotalMoney float64
			endStr := fmt.Sprintf("%v:00", period.End)
			if period.End < 10 {
				endStr = fmt.Sprintf("0%v:00", period.End)
			}
			startStr := fmt.Sprintf("%v:00", period.Start)
			if period.Start < 10 {
				startStr = fmt.Sprintf("0%v:00", period.Start)
			}
			var tempPrice float64
			tempPrice, _ = strconv.ParseFloat(period.IdlePrice, 10)
			if l.member == 1 {
				tempPrice, _ = strconv.ParseFloat(period.MemberPrice, 10)
			}
			//for _, index := range periods {
			//	period := l.periods[int64(index)]
			var minutePrice float64
			var totalMinute int64
			var halfOrHourPrice float64
			var minute int64
			if totalMoney <= 0 {
				continue
			}
			//halfHourPrice, _ := decimal.NewFromFloat(period.Price).Div(decimal.NewFromInt(2)).Float64()
			if currentTime.Format("15:04") == endStr {
				//fmt.Println("跳过本次日期", currentTime.Format(time.DateTime), period.End, period.Start)
				continue
			}
			tempCurrentTime := currentTime
			minutePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(60)).Float64()
			totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Ceil().IntPart()

			tempTotalMinute, _ := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Float64()
			tempTotalMinuteWhole := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			subTotalMinute, _ := decimal.NewFromFloat(tempTotalMinute).Sub(decimal.NewFromInt(tempTotalMinuteWhole)).Float64()
			// 判断 如果小于1分钟价格则不取整
			if subTotalMinute < 0.001 {
				totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			}

			// 不足半小时计费按小时计费，超过半小时按分钟计费
			if ContainsSliceInt64([]int64{6, 7}, l.chargingMode) {
				halfOrHourPrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(2)).Float64()
				minute = 30
			}
			// 不足一小时计费按小时计费，超过一小时按分钟计费
			if ContainsSliceInt64([]int64{8, 9}, l.chargingMode) {
				halfOrHourPrice = tempPrice
				minute = 60
			}

			// 跨日
			if startStr > endStr {
				if currentTime.Format("15:04") >= startStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v %v", time.Unix(currentTime.Unix()+86400, 0).Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr && endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(86400*time.Second).Format("2006-01-02")), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			// 当日
			if startStr < endStr && currentTime.Format("15:04") >= startStr && currentTime.Format("15:04") < endStr {
				periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
				if endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(time.Second*86400).Format("2006-01-02")), time.Local)
				}
				duration = periodEndTime.Sub(currentTime)
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
			if durationMinute >= 1 {
				haltHour := decimal.NewFromInt(durationMinute).Div(decimal.NewFromInt(minute)).Ceil().IntPart()
				maxMinute := decimal.NewFromInt(haltHour).Mul(decimal.NewFromInt(minute)).IntPart()
				subMinute := decimal.NewFromInt(maxMinute).Sub(decimal.NewFromInt(durationMinute)).IntPart()
				surplusMinute := decimal.NewFromInt(minute).Sub(decimal.NewFromInt(subMinute)).IntPart()
				surplusMoney, _ := decimal.NewFromInt(haltHour - 1).Mul(decimal.NewFromFloat(halfOrHourPrice)).Float64()
				surplusMinuteMoney, _ := decimal.NewFromInt(surplusMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
				surplusMoney, _ = decimal.NewFromFloat(surplusMoney).Add(decimal.NewFromFloat(surplusMinuteMoney)).Float64()
				totalMoney -= surplusMoney
				hourTotalMoney += surplusMoney
				// 小于0.001元，强制至为0元,因为已不足按1元一小时，每分钟价格
				if totalMoney < 0.001 {
					hourTotalMoney += totalMoney
					totalMoney = 0
				}

				Tduration := decimal.NewFromInt(durationMinute).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
			}
		}
	}
	//hourPeriodLists := l.moneyTransferHourPeriodList(periodList)
	//fmt.Println(hourPeriodLists)
	return startDate, lastEndTime.Format("2006-01-02 15:04"), periodList
}

// 金额算出会有误差，具体以结束计算为准(以10分钟作为一个收费周期，第1分钟后开始计费)[不足周期计费或跨时段，剩余金额则按分钟计算]
func (l *ChargingTransfer) moneyTransferCycleAndMinuteTime(money float64, startDate string) (string, string, []*PeriodList) {
	currentTime, _ := time.ParseInLocation("2006-01-02 15:04", startDate, time.Local)
	var lastEndTime time.Time
	periodList := make([]*PeriodList, 0)
	//periods := l.sortPeriods()
	totalMoney := money
	lastEndTime = currentTime
	for {
		if totalMoney <= 0 {
			break
		}
		periods := l.sortPeriods(lastEndTime)
		var periodEndTime time.Time
		var duration time.Duration

		for index, period := range periods.Hour {
			var hourTotalMoney float64
			endStr := fmt.Sprintf("%v:00", period.End)
			if period.End < 10 {
				endStr = fmt.Sprintf("0%v:00", period.End)
			}
			startStr := fmt.Sprintf("%v:00", period.Start)
			if period.Start < 10 {
				startStr = fmt.Sprintf("0%v:00", period.Start)
			}
			var tempPrice float64
			tempPrice, _ = strconv.ParseFloat(period.IdlePrice, 10)
			if l.member == 1 {
				tempPrice, _ = strconv.ParseFloat(period.MemberPrice, 10)
			}
			//for _, index := range periods {
			//	period := l.periods[int64(index)]
			var minutePrice float64
			var totalMinute int64
			//var halfOrHourPrice float64
			//var minute int64
			var cyclePrice float64
			if totalMoney <= 0 {
				continue
			}
			//halfHourPrice, _ := decimal.NewFromFloat(period.Price).Div(decimal.NewFromInt(2)).Float64()
			if currentTime.Format("15:04") == endStr {
				//fmt.Println("跳过本次日期", currentTime.Format(time.DateTime), period.End, period.Start)
				continue
			}
			tempCurrentTime := currentTime
			minutePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(60)).Float64()
			totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Ceil().IntPart()

			tempTotalMinute, _ := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).Float64()
			tempTotalMinuteWhole := decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			subTotalMinute, _ := decimal.NewFromFloat(tempTotalMinute).Sub(decimal.NewFromInt(tempTotalMinuteWhole)).Float64()
			// 判断 如果小于1分钟价格则不取整
			if subTotalMinute < 0.001 {
				totalMinute = decimal.NewFromFloat(totalMoney).Div(decimal.NewFromFloat(minutePrice)).IntPart()
			}

			if l.cycleMinute == 30 {
				cyclePrice, _ = decimal.NewFromFloat(tempPrice).Div(decimal.NewFromInt(2)).Float64()
			}
			if l.cycleMinute == 60 {
				cyclePrice = tempPrice
			}
			if l.cycleMinute != 30 && l.cycleMinute != 60 {
				cyclePrice, _ = decimal.NewFromFloat(minutePrice).Mul(decimal.NewFromInt(l.cycleMinute)).Float64()
			}

			// 跨日
			if startStr > endStr {
				if currentTime.Format("15:04") >= startStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%v %v", time.Unix(currentTime.Unix()+86400, 0).Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				if currentTime.Format("15:04") < endStr && endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(86400*time.Second).Format("2006-01-02")), time.Local)
					duration = periodEndTime.Sub(currentTime)
				}
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			// 当日
			if startStr < endStr && currentTime.Format("15:04") >= startStr && currentTime.Format("15:04") < endStr {
				periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s %s", currentTime.Format("2006-01-02"), endStr), time.Local)
				if endStr == "24:00" {
					periodEndTime, _ = time.ParseInLocation("2006-01-02 15:04", fmt.Sprintf("%s 00:00", currentTime.Add(time.Second*86400).Format("2006-01-02")), time.Local)
				}
				duration = periodEndTime.Sub(currentTime)
				tempTotalEndTime := currentTime.Add(time.Duration(totalMinute) * time.Minute)
				if tempTotalEndTime.Unix() < periodEndTime.Unix() {
					periodEndTime = tempTotalEndTime
					duration = periodEndTime.Sub(currentTime)
				}
				lastEndTime = periodEndTime
				currentTime = periodEndTime
			}
			durationMinute := decimal.NewFromFloat(duration.Minutes()).IntPart()
			if durationMinute >= 1 {
				haltHour := decimal.NewFromInt(durationMinute).Div(decimal.NewFromInt(l.cycleMinute)).Ceil().IntPart()
				maxMinute := decimal.NewFromInt(haltHour).Mul(decimal.NewFromInt(l.cycleMinute)).IntPart()
				subMinute := decimal.NewFromInt(maxMinute).Sub(decimal.NewFromInt(durationMinute)).IntPart()
				surplusMinute := decimal.NewFromInt(l.cycleMinute).Sub(decimal.NewFromInt(subMinute)).IntPart()
				surplusMoney, _ := decimal.NewFromInt(haltHour - 1).Mul(decimal.NewFromFloat(cyclePrice)).Float64()
				surplusMinuteMoney, _ := decimal.NewFromInt(surplusMinute).Mul(decimal.NewFromFloat(minutePrice)).Float64()
				surplusMoney, _ = decimal.NewFromFloat(surplusMoney).Add(decimal.NewFromFloat(surplusMinuteMoney)).Float64()
				totalMoney -= surplusMoney
				hourTotalMoney += surplusMoney
				// 小于0.001元，强制至为0元,因为已不足按1元一小时，每分钟价格
				if totalMoney < 0.001 {
					hourTotalMoney += totalMoney
					totalMoney = 0
				}

				Tduration := decimal.NewFromInt(durationMinute).IntPart()
				periodList = append(periodList, &PeriodList{
					StartTime:      tempCurrentTime.Format("2006-01-02 15:04"),
					EndTime:        lastEndTime.Format("2006-01-02 15:04"),
					Index:          index,
					Duration:       Tduration,
					Start:          startStr,
					End:            endStr,
					Price:          tempPrice,
					TotalPrice:     totalMoney,
					HourTotalMoney: hourTotalMoney,
				})
			}
		}
	}
	//hourPeriodLists := l.moneyTransferHourPeriodList(periodList)
	//fmt.Println(hourPeriodLists)
	return startDate, lastEndTime.Format("2006-01-02 15:04"), periodList
}

// MoneyTransfer 仅按分钟计费时反算时长，其他模式保留起始时间且不生成明细。
func (l *ChargingTransfer) MoneyTransfer(money float64, startDate string) (string, string, map[string]HourPeriodList) {
	if l.chargingMode != 1 {
		return startDate, startDate, nil
	}
	const layout = "2006-01-02 15:04"
	start, err := time.ParseInLocation(layout, startDate, time.Local)
	if err != nil || money <= 0 {
		return startDate, startDate, nil
	}
	if l.periods.hasStairs() {
		charge := NewChargeMode(l.periods, l.member, l.chargingMode, l.cycleMinute)
		_, end, items := charge.stairs(start, 0, decimal.NewFromFloat(money))
		return startDate, end.Format(layout), items
	}
	// 非阶梯按实际可购买分钟反算，封顶额度与正算共用同一套累计逻辑。
	items := make(map[string]HourPeriodList)
	paid := make(map[time.Time]decimal.Decimal)
	balance := decimal.NewFromFloat(money)
	at := start
	lastPaid := start
	for {
		period, ok := l.periods.periodAt(at, l.member)
		if !ok || period.Price < 0 {
			break
		}
		rate := decimal.NewFromFloat(period.Price)
		for at.Before(period.EndTime) {
			// 整个节假日年度都没有可扣金额时，避免免费配置导致无限循环。
			if !at.Before(lastPaid.AddDate(1, 0, 1)) {
				return startDate, lastPaid.Format(layout), nil
			}
			end := at.Add(time.Duration(60-at.Minute()) * time.Minute)
			minutes := int64(end.Sub(at) / time.Minute)
			raw := rate.Mul(decimal.NewFromInt(minutes)).Div(decimal.NewFromInt(60))
			cost, isCovered := period.cappedPrice(at, l.member, raw, paid)
			// 余额刚好用完时，只延续已付满的封顶时段。
			if balance.IsZero() && !isCovered {
				return startDate, at.Format(layout), items
			}
			isCapped := cost.LessThan(raw)
			isPartial := cost.GreaterThan(balance)
			if isPartial {
				isCapped = false
				minutes = balance.Mul(decimal.NewFromInt(60)).Div(rate).Ceil().IntPart()
				end = at.Add(time.Duration(minutes) * time.Minute)
				cost = balance
			}
			price, _ := cost.Float64()
			item := HourPeriodList{
				StartDate: at.Format(layout), EndDate: end.Format(layout),
				Duration: minutes, HourPrice: period.Price, Price: price,
			}
			if isCapped {
				item.HourPeak = 1
				item.HourPeakPrice = price
			}
			items[at.Format("2006-01-02 15")] = item
			if isPartial {
				return startDate, item.EndDate, items
			}
			balance = balance.Sub(cost)
			at = end
			if cost.IsPositive() {
				lastPaid = end
			}
		}
	}
	return startDate, at.Format(layout), items
}
