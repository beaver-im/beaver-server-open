package portal_bot

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type ResetBotSecretLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 重置加签密钥
func NewResetBotSecretLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetBotSecretLogic {
	return &ResetBotSecretLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ResetBotSecret", ctx),
	}
}

func (l *ResetBotSecretLogic) ResetBotSecret(req *types.ResetBotSecretReq) (resp *types.ResetBotSecretRes, err error) {
	// todo: add your logic here and delete this line

	return
}
