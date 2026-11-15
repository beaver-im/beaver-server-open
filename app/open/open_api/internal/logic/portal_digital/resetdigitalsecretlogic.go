package portal_digital

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type ResetDigitalSecretLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 重置外接凭据密钥
func NewResetDigitalSecretLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetDigitalSecretLogic {
	return &ResetDigitalSecretLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ResetDigitalSecret", ctx),
	}
}

func (l *ResetDigitalSecretLogic) ResetDigitalSecret(req *types.ResetDigitalSecretReq) (resp *types.ResetDigitalSecretRes, err error) {
	// todo: add your logic here and delete this line

	return
}
