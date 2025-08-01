package db

import (
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type (
	Config struct {
		// DataSource dsn 配置，例如：
		DataSource string `envconfig:"MYSQL_DATASOURCE" default:"root:root@tcp(127.0.0.1:3308)/adserving?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai"`
		// MaxIdleConns 用于设置连接池中空闲连接的最大数量.
		MaxIdleConns int `envconfig:"MYSQL_MAXIDLECONNS" default:"10"`
		// ConnMaxLifetime 设置连接可复用的最大时间，单位：秒.
		ConnMaxLifetime int `envconfig:"MYSQL_CONNMAXLIFETIME" default:"30"`
		// MaxOpenConns 设置打开数据库连接的最大数量.
		MaxOpenConns int `envconfig:"MYSQL_MAXOPENCONNS" default:"300"`
		// MysqlDebug 打印sql查询日期
		MysqlDebug bool `envconfig:"MYSQL_DEBUG" default:"false"`
		// NotQueryAdnIds
		NotQueryAdnIds []string `envconfig:"NOT_QUERY_ADN_IDS" default:""`
		// EcpmQueryFromPoint
		EcpmQueryFromPoint bool `envconfig:"ECPM_QUERY_FROM_POINT" default:"false"`
		// SigmobReportEcpm
		SigmobReportEcpm bool `envconfig:"SIGMOB_REPORT_ECPM" default:"true"`
	}
)

// New connect to a database and return it's instance.
func New(cfg *Config) (*gorm.DB, error) {
	loggerConfig := logger.Config{
		IgnoreRecordNotFoundError: true, // Ignore ErrRecordNotFound error for logger
	}

	if cfg.MysqlDebug {
		loggerConfig.LogLevel = logger.Info // 日志级别
	}

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		loggerConfig,
	)

	db, err := gorm.Open(mysql.Open(cfg.DataSource), &gorm.Config{
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
		QueryFields: true,
		Logger:      newLogger,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	return db, nil
}
