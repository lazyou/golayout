package main

import (
	"flag"
	"github.com/joho/godotenv"
	"golayout/cmd/api"
	"golayout/cmd/artisan"
	"golayout/cmd/cron"
	"golayout/internal/config"
	"golayout/internal/container"
	"os"

	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use:   "go-layout",
		Short: "go-layout service",
		Long:  `集成 http api server 及 cron server.`,
	}
)

func addCommand(c *container.Container) {
	rootCmd.AddCommand(api.New(c).Cmd())
	rootCmd.AddCommand(cron.New(c).Cmd())
	rootCmd.AddCommand(artisan.New(c).Cmd())
}

func main() {
	var envfile string
	flag.StringVar(&envfile, "env-file", ".env", "Read in a file of environment variables")
	flag.Parse()

	// Load 将读取您的 env 文件并将其加载到此进程的 env 中
	if err := godotenv.Load(envfile); err != nil && !os.IsNotExist(err) {
		panic(err)
	}

	conf, err := config.Environ()
	if err != nil {
		panic(err)
	}

	addCommand(container.New(conf))
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
