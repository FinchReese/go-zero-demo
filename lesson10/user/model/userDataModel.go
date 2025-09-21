package model

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserDataModel = (*customUserDataModel)(nil)

type (
	// UserDataModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserDataModel.
	UserDataModel interface {
		userDataModel
		TransInsert(ctx context.Context, data *UserData, session sqlx.Session) (sql.Result, error)
	}

	customUserDataModel struct {
		*defaultUserDataModel
	}
)

// NewUserDataModel returns a model for the database table.
func NewUserDataModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) UserDataModel {
	return &customUserDataModel{
		defaultUserDataModel: newUserDataModel(conn, c, opts...),
	}
}

func (m *customUserDataModel) TransInsert(ctx context.Context, data *UserData, session sqlx.Session) (sql.Result, error) {
	goZeroDemoUserDataIdKey := fmt.Sprintf("%s%v", cacheGoZeroDemoUserDataIdPrefix, data.Id)
	goZeroDemoUserDataUserIdKey := fmt.Sprintf("%s%v", cacheGoZeroDemoUserDataUserIdPrefix, data.UserId)
	ret, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?)", m.table, userDataRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.UserId, data.Data)
	}, goZeroDemoUserDataIdKey, goZeroDemoUserDataUserIdKey)
	return ret, err
}
