package logic

import (
	"context"

	"go-zero-demo/lesson18/user-api/internal/svc"
	"go-zero-demo/lesson18/user-api/internal/types"
	"go-zero-demo/lesson18/user-rpc/userservice"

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
	rpcResp, rpcErr := l.svcCtx.UserRpcClient.UserInfo(l.ctx, &userservice.UserInfoReq{
		Id: req.UserId,
	})
	if rpcErr != nil {
		return nil, rpcErr
	}

	return &types.UserInfoResp{
		UserId: rpcResp.Id,
		Name:   rpcResp.Nickname,
	}, nil
}
