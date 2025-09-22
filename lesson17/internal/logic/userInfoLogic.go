package logic

import (
	"context"
	"errors"

	"go-zero-demo/lesson17/internal/svc"
	"go-zero-demo/lesson17/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserInfoLogic {
	return &UserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserInfoLogic) UserInfo(in *pb.UserInfoReq) (*pb.UserInfoResp, error) {
	idToName := map[int64]string{
		1: "张三",
		2: "李四",
		3: "王五",
	}
	name, ok := idToName[in.Id]
	if !ok {
		return nil, errors.New("user not found")
	}

	return &pb.UserInfoResp{
		Id:       in.Id,
		Nickname: name,
	}, nil
}
