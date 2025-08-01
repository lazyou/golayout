package timex

import (
	"strconv"
	"time"
)

type Timex struct {
}

func New() *Timex {
	return &Timex{}
}

func (s Timex) TodayDay() uint {
	day := time.Now().Format("20060102")

	return s.formatUint(day)
}

func (s Timex) Yesterday() uint {
	day := time.Now().AddDate(0, 0, -1).Format("20060102")

	return s.formatUint(day)
}

func (s Timex) YesterdayTimeString() uint {
	day := time.Now().AddDate(0, 0, -1).Format("2006-01-02 15:04:05")

	return s.formatUint(day)
}

func (s Timex) NowTimeString() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func (s Timex) ToDateDay(ut int64) string {
	return time.Unix(ut, 0).Format("2006-01-02")
}

func (s Timex) ToHm(ut int64) string {
	return time.Unix(ut, 0).Format("15:04")
}

func (s Timex) formatUint(date string) uint {
	d, _ := strconv.Atoi(date)

	return uint(d)
}
