package main

import (
	"flag"
	"fmt"
	"time"

	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/server"

	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// var configFile = flag.String("f", "etc/wallet.toml", "the config file")
var chain = flag.String("chain", "eth", "the chain to use")

func main() {
	flag.Parse()
	fmt.Printf("Current use chain: %s\n", *chain)
	var c *config.Config = &config.Config{}
	conf.MustLoad(fmt.Sprintf("etc/wallet-%s.toml", *chain), c)
	c.Chain.ChainName = *chain
	ctx := svc.NewServiceContext(c)

	db := initDB(c)
	ctx.DB = db

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {

		walletsvr.RegisterWalletServiceServer(grpcServer, server.NewWalletServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}

func initDB(c *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(c.Database.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 日志模式
	})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// 配置连接池
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)           // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大存活时间
	fmt.Printf("Database connected")
	return db
}

// todo load chain config from db
// todo timer
// todo abstract queue
