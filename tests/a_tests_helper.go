package tests

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"golayout/internal/config"
	"golayout/internal/container"
	"golayout/internal/job"
	"os"
)

var testDi = testInitDi()

type NotFoundError struct {
	File string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("file %q not found", e.File)
}

func testInitDi() *container.Container {
	// 单测需要先初始化 .env 的配置，免得走默认配置!!!
	if err := godotenv.Load("../.env"); err != nil && !os.IsNotExist(err) {
		fmt.Printf("load env err: %v", err)
		return nil
	}

	conf, err := config.Environ()
	if err != nil {
		fmt.Printf("conf err: %v", err)
	}

	fmt.Printf("testInitDi. RunMode: %s. MysqlDebug: %v. \n\n", conf.Server.RunMode, conf.Mysql.MysqlDebug)
	fmt.Println("testInitDi 配置文件以 yaml 格式输出:")
	fmt.Println(conf.String())

	return container.New(conf)
}

func testPrintAny(val interface{}) {
	fmt.Printf("%#v", val)
}

func testPrintlnAny(val interface{}) {
	fmt.Printf("\n%#v\n", val)
}

func testPrintNameVal(name string, val interface{}) {
	fmt.Print("\n" + name + " : ")
	fmt.Printf("%#v\n", val)
}

func testPrintNameValExit(name string, val interface{}) {
	fmt.Print(name + " : ")
	fmt.Printf("%#v\n", val)
	os.Exit(0)
}

// 数据入队列
func testLpushDemoQueue(userId int) error {
	arpuQueue := &job.DemoQueueStruct{
		UserId: int64(userId),
		Name:   "demo",
		Age:    18,
	}

	marshal, err := json.Marshal(arpuQueue)
	if err != nil {
		testDi.Logger.Sugar().Errorf("json.Marshal err=%v", err)
		return err
	}

	_, err = testDi.Cache.LPush(testDi.CacheKey.DemoQueue(), marshal)
	if err != nil {
		testDi.Logger.Sugar().Errorf("cache.LPush err=%v", err)
		return err
	}

	return nil
}
