package logic

import (
	"context"
	"errors"

	"go-zero-demo/lesson7/user/internal/svc"
	"go-zero-demo/lesson7/user/internal/types"
	"go-zero-demo/lesson7/user/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserInfoLogic) UserInfo(req *types.UserInfoReq) (resp *types.UserInfoResp, err error) {
	userInfo, sqlErr := l.svcCtx.UserModel.FindOne(l.ctx, req.UserId)
	if sqlErr != nil || userInfo == nil {
		if sqlErr == model.ErrNotFound {
			return nil, errors.New("Not Found")
		}
		return nil, errors.New("Query Error")
	}
	resp = &types.UserInfoResp{}
	resp.UserId = req.UserId
	resp.Name = userInfo.Nickname
	return resp, nil
}
