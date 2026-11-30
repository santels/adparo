package career

import "time"

const MonthLayout = "2006-01"

func ParseMonth(value string) (time.Time, error) {
	return time.Parse(MonthLayout, value)
}
