package helper

import (
	"fmt"
	"os"
)

// DebugPrintAny 执行流程太复杂, 本地开发专用log, 记录step
func DebugPrintAny(confServerRunMode string, val ...interface{}) {
	if confServerRunMode == "debug" {
		fmt.Printf("debug log: %#v\n", val)
	}
}

// 辅助打印方法，理论上只在开发过程中使用，不该出现在正式代码里

func PrintAny(val interface{}) {
	fmt.Printf("%#v\n", val)
}

func PrintlnAny(val interface{}) {
	fmt.Printf("%#v\n\n", val)
}

func PrintNameVal(name string, val interface{}) {
	fmt.Print(name + " : ")
	fmt.Printf("%#v\n\n", val)
}

func PrintNameValExit(name string, val interface{}) {
	fmt.Print(name + " : ")
	fmt.Printf("%#v\n\n", val)
	os.Exit(0)
}
