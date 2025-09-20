package svc

import (
	"go-zero-demo/user/internal/config"
	"go-zero-demo/user/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config   config.Config
	UserInfo model.UserinfoModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:   c,
		UserInfo: model.NewUserinfoModel(sqlx.NewMysql(c.DB.DataSource)),
	}
}
