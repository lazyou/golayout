package api

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"golayout/internal/container"
	"golayout/internal/middleware"
	"golayout/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

type Api struct {
	container *container.Container
}

func New(c *container.Container) *Api {
	return &Api{c}
}

func (s *Api) Cmd() *cobra.Command {
	return &cobra.Command{
		Use:   "api",
		Short: "start the api server",
		Long:  `启动 api server`,
		Run: func(cmd *cobra.Command, args []string) {
			s.run()
		},
	}
}

func (s *Api) run() {
	gin.SetMode(s.container.Config.Server.RunMode)
	mdw := middleware.New(s.container)
	endPoint := ":" + s.container.Config.Server.Port
	maxHeaderBytes := 1 << 20

	srv := &http.Server{
		Addr:           endPoint,
		Handler:        router.New(s.container, mdw).Registry(), // 【路由注册】
		ReadTimeout:    time.Duration(s.container.Config.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(s.container.Config.Server.WriteTimeout) * time.Second,
		MaxHeaderBytes: maxHeaderBytes,
	}

	go func() {
		// 服务连接
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("[info] start http server listening %s", endPoint)

	// 等待中断信号以优雅地关闭服务器（设置 5 秒的超时时间）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit // 阻塞等待 终端信号
	log.Println("Shutdown Server ...")

	// 创建一个带有超时的 context, 用于控制关闭过程, 这里5秒后关闭 http 服务
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server Shutdown:", err)
	}
	log.Println("Server exiting")
}
