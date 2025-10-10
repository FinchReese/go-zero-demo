package logic

import (
	"context"

	"go-zero-demo/lesson18/user-api/internal/svc"
	"go-zero-demo/lesson18/user-api/internal/types"
	"go-zero-demo/lesson18/user-rpc/userservice"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserNameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserNameLogic {
	return &GetUserNameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserNameLogic) GetUserName(req *types.GetUserNameReq) (resp *types.GetUserNameResp, err error) {
	rpcResp, rpcErr := l.svcCtx.UserRpcClient.UserInfo(l.ctx, &userservice.UserInfoReq{
		Id: req.UserId,
	})
	if rpcErr != nil {
		return nil, rpcErr
	}

	return &types.GetUserNameResp{
		UserId: rpcResp.Id,
		Name:   rpcResp.Nickname,
	}, nil
}
