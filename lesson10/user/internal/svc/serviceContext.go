package svc

import (
	"go-zero-demo/lesson10/user/internal/config"
	"go-zero-demo/lesson10/user/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config        config.Config
	UserModel     model.UserModel
	UserDataModel model.UserDataModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.DB.DataSource)
	return &ServiceContext{
		Config:        c,
		UserModel:     model.NewUserModel(conn, c.Cache),
		UserDataModel: model.NewUserDataModel(conn, c.Cache),
	}
}
