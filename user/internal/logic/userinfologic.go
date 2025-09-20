package logic

import (
	"context"
	"errors"

	"go-zero-demo/user/internal/svc"
	"go-zero-demo/user/internal/types"
	"go-zero-demo/user/model"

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
	userInfo, sqlErr := l.svcCtx.UserInfo.FindOne(l.ctx, req.UserId)
	if sqlErr != nil || userInfo == nil {
		if sqlErr == model.ErrNotFound {
			return nil, errors.New("Not Found")
		}
		return nil, errors.New("Query Error")
	}
	resp = &types.UserInfoResp{}
	resp.UserId = req.UserId
	resp.Name = userInfo.Name
	return resp, nil
}
