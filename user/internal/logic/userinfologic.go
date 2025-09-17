package logic

import (
	"context"

	"go-zero-demo/user/internal/svc"
	"go-zero-demo/user/internal/types"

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
	// todo: add your logic here and delete this line
	id2name := map[int64]string{1: "zhangsan", 2: "lisi"}
	name := "unknown"
	if queryName, ok := id2name[req.UserId]; ok {
		name = queryName
	}
	resp = &types.UserInfoResp{
		UserId: req.UserId,
		Name:   name,
	}
	return
}
