package auth

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type ResetOauthSecretLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 重置应用密钥
func NewResetOauthSecretLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetOauthSecretLogic {
	return &ResetOauthSecretLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ResetOauthSecret", ctx),
	}
}

func (l *ResetOauthSecretLogic) ResetOauthSecret(req *types.ResetOauthSecretReq) (resp *types.ResetOauthSecretRes, err error) {
	// todo: add your logic here and delete this line

	return
}
