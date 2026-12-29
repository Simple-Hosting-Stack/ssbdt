package utility

import "time"

func GetFormattedTimestamp() string {
	return time.Now().Format("20060102150405")
}
