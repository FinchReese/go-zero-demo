package model

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ UserinfoModel = (*customUserinfoModel)(nil)

type (
	// UserinfoModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserinfoModel.
	UserinfoModel interface {
		userinfoModel
		withSession(session sqlx.Session) UserinfoModel
	}

	customUserinfoModel struct {
		*defaultUserinfoModel
	}
)

// NewUserinfoModel returns a model for the database table.
func NewUserinfoModel(conn sqlx.SqlConn) UserinfoModel {
	return &customUserinfoModel{
		defaultUserinfoModel: newUserinfoModel(conn),
	}
}

func (m *customUserinfoModel) withSession(session sqlx.Session) UserinfoModel {
	return NewUserinfoModel(sqlx.NewSqlConnFromSession(session))
}
