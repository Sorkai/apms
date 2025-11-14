package utils

import "time"

// SecondsToDuration 将秒转换为time.Duration，输入无效时默认为1小时
func SecondsToDuration(seconds int64) time.Duration {
	if seconds <= 0 {
		seconds = 3600
	}
	return time.Duration(seconds) * time.Second
}
