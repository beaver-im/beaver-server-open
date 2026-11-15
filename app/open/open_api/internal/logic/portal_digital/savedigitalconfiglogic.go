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

type SaveDigitalConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 保存数字伙伴编排配置
func NewSaveDigitalConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDigitalConfigLogic {
	return &SaveDigitalConfigLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SaveDigitalConfig", ctx),
	}
}

func (l *SaveDigitalConfigLogic) SaveDigitalConfig(req *types.SaveDigitalConfigReq) (resp *types.SaveDigitalConfigRes, err error) {
	// todo: add your logic here and delete this line

	return
}
