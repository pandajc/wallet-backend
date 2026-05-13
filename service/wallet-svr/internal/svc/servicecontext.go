package svc

import (
	"fmt"
	"sync"
	"time"

	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/event"

	"github.com/patrickmn/go-cache"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config     *config.Config
	DB         *gorm.DB
	LocalCache *cache.Cache
	EventBus   *event.EventBus
}

var serviceContext *ServiceContext
var svcCtxOnce sync.Once

func NewServiceContext(c *config.Config) *ServiceContext {
	svcCtxOnce.Do(func() {
		serviceContext = &ServiceContext{
			Config: c,
		}
		serviceContext.DB = initDB(c)
		serviceContext.LocalCache = cache.New(5*time.Minute, 10*time.Minute)
		serviceContext.EventBus = event.NewEventBus()
	})
	return serviceContext
}

func initDB(c *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(c.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// 配置连接池
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大存活时间
	query.SetDefault(db)
	fmt.Printf("Database connected")
	return db
}
