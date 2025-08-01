package container

import (
	"go.uber.org/zap/zapcore"
	"golayout/internal/config"
	"golayout/internal/pkg/cache"
	cacheKey "golayout/internal/pkg/cache/key"
	"golayout/internal/pkg/db"
	"golayout/internal/pkg/hashid"
	"golayout/internal/pkg/request"
	"golayout/internal/pkg/response"
	"golayout/internal/pkg/timex"
	"golayout/pkg/hash"
	"golayout/pkg/helper"
	"golayout/pkg/ipx"
	"golayout/pkg/jwt"
	"golayout/pkg/random"
	"golayout/pkg/signature"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Container 依赖容器 - 通常不包含业务逻辑, 而是各种功能架构代码、工具封装, 然后注入到各个地方.
type Container struct {
	Config    *config.Config
	Response  *response.Response
	Jwt       *jwt.JWT
	Logger    *zap.Logger
	DB        *gorm.DB
	Model     *Model
	Signature *signature.Signature
	Cache     cache.Cache
	Random    *random.Random
	CacheKey  *cacheKey.Key
	Timex     *timex.Timex
	Ipx       *ipx.Ipx
	HashId    *hashid.HashID
	Hash      *hash.Hash
	Helper    *helper.Helper
	Request   *request.Request
}

func New(c *config.Config) *Container {
	container := &Container{
		Config:    c,
		Logger:    newZap(c),
		Response:  response.New(),
		Jwt:       jwt.New(c.JWT.Secret, c.JWT.Issuer, c.JWT.Subject, c.JWT.Expire),
		DB:        newDb(c),
		Signature: signature.New(),
		Random:    random.New(),
		CacheKey:  cacheKey.New(),
		Timex:     timex.New(),
		Ipx:       ipx.New(),
		HashId:    hashid.New(c),
		Hash:      hash.New(),
		Helper:    helper.New(),
	}

	// container.Model = newModel(container.DB, container.Cache, container.CacheKey, container.Config)
	container.Model = newModel(container.DB)
	container.Request = request.NewRequest(container.Logger)
	container.Cache = cache.NewRedis(c.Redis.Addr, c.Redis.Password, c.Redis.DB, container.Logger)

	return container
}

func newZap(c *config.Config) *zap.Logger {
	zapConfig := zap.NewProductionConfig()
	zapConfig.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("2006-01-02 15:04:05.000"))
	}
	logger, err := zapConfig.Build()
	if err != nil {
		panic(err)
	}

	return logger
}

func newDb(c *config.Config) *gorm.DB {
	dbx, err := db.New(&c.Mysql)
	if err != nil {
		panic(err)
	}

	return dbx
}
