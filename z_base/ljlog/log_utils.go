package ljlog

import (
	"fmt"
	"time"
)

// 打印日志工具

func Log(tag string, message string) {
	fmt.Printf("%s:[%s]:%s \n", time.Now().Format("2006/01/02 15:04:05"), tag, message)
}

func LogError(tag string, message string) {
	fmt.Printf("%s:[%s][ERROR]:%s \n", time.Now().Format("2006/01/02 15:04:05"), tag, message)
}
