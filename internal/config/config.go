package config

import (
	"github.com/kelseyhightower/envconfig"
	"golayout/internal/pkg/db"
	"gopkg.in/yaml.v2"
)

type (
	// Config provides the system configuration.
	Config struct {
		AppName  string `envconfig:"APP_NAME" default:"go-layout"`
		Server   Server
		JWT      JWT
		Mysql    db.Config
		Redis    Redis
		Security Security
		HashID   HashID
		Schedule Schedule
	}

	// Server provides the server configuration.
	Server struct {
		Host  string `envconfig:"SERVER_HOST" default:"localhost"`
		Port  string `envconfig:"SERVER_PORT" default:"8080"`
		Proto string `envconfig:"SERVER_PROTO" default:"http"`
		// RunMode debug or release
		RunMode      string `envconfig:"SERVER_RUNMODE" default:"debug"`
		ReadTimeout  int    `envconfig:"SERVER_READTIMEOUT" default:"60"`
		WriteTimeout int    `envconfig:"SERVER_WRITETIMEOUT" default:"60"`
		// ENV dev or testing or prod
		ENV string `envconfig:"SERVER_ENV" default:"dev"`
	}

	JWT struct {
		Secret  string `envconfig:"JWT_SECRET"`
		Issuer  string `envconfig:"JWT_ISSUER" default:"xxx"`
		Subject string `envconfig:"JWT_SUBJECT" default:"yyy"`
		Expire  int64  `envconfig:"JWT_EXPIRE" default:"86400"`
	}

	Redis struct {
		Addr     string `envconfig:"REDIS_ADDR" default:"localhost:6379"`
		Password string `envconfig:"REDIS_PASSWORD"`
		DB       int    `envconfig:"REDIS_DB" default:"0"`
	}

	Security struct {
		Key        string `envconfig:"SECURITY_KEY"`
		H5Key      string `envconfig:"SECURITY_H5_KEY"`
		VerifySign bool   `envconfig:"SECURITY_VERIFY_SIGN" default:"true"`
	}

	HashID struct {
		Alphabet  string `envconfig:"HASH_ID_ALPHABET"`
		Salt      string `envconfig:"HASH_ID_SALT" default:"salt"`
		MinLength int    `envconfig:"HASH_ID_MIN_LENGTH" default:"30"`
	}

	Schedule struct {
		DemoQueueNum int `envconfig:"SCHEDULE_DEMO_QUEUE_NUM" default:"1"`
	}
)

// Environ 从环境变量中载入 .env 的配置,
// 在此之前先通过 godotenv.Load() 将 .env 配置载入 进程环境变量中, 所以这里才能被读取到
func Environ() (*Config, error) {
	cfg := &Config{}
	err := envconfig.Process("", cfg)
	return cfg, err
}

// String returns the configuration in string format.
func (s *Config) String() string {
	out, _ := yaml.Marshal(s)
	return string(out)
}
