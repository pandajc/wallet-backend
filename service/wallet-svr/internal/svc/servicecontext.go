package svc

import "wallet-backend/service/wallet-svr/internal/config"

type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {

	sc := &ServiceContext{
		Config: c,
	}

	return sc
}
