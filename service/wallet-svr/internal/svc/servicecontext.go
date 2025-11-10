package svc

import (
	"wallet-backend/service/wallet-svr/internal/config"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config *config.Config
	DB     *gorm.DB
}

func NewServiceContext(c *config.Config) *ServiceContext {

	sc := &ServiceContext{
		Config: c,
	}

	return sc
}
