package user

import (
	"context"

	"go-zero-demo/lesson10/user/internal/svc"
	"go-zero-demo/lesson10/user/internal/types"
	"go-zero-demo/lesson10/user/model"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type CreateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建用户
func NewCreateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateUserLogic {
	return &CreateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateUserLogic) CreateUser(req *types.CreateUserReq) (resp *types.CreateUserResp, err error) {
	resp = &types.CreateUserResp{
		Flag: false,
	}
	// 因为需要同时更新user和user_data两张表，所以需要使用事务
	err = l.svcCtx.UserModel.TransactCtx(context.TODO(), func(ctx context.Context, session sqlx.Session) error {
		// 插入user表
		user := model.User{
			Nickname: req.Nickname,
			Mobile:   req.Mobile,
		}
		res, sqlErr := l.svcCtx.UserModel.TransInsert(ctx, &user, session)
		if sqlErr != nil {
			return sqlErr
		}
		userId, sqlErr := res.LastInsertId()
		if sqlErr != nil {
			return sqlErr
		}
		// 插入user_data表
		userData := model.UserData{
			UserId: userId,
			Data:   "xxx",
		}
		_, sqlErr = l.svcCtx.UserDataModel.TransInsert(ctx, &userData, session)
		if sqlErr != nil {
			return sqlErr
		}
		resp.Flag = true
		return nil
	})

	return
}
