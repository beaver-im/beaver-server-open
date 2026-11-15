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

type SaveDigitalKnowledgeSourceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 新建 / 更新知识源
func NewSaveDigitalKnowledgeSourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDigitalKnowledgeSourceLogic {
	return &SaveDigitalKnowledgeSourceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("SaveDigitalKnowledgeSource", ctx),
	}
}

func (l *SaveDigitalKnowledgeSourceLogic) SaveDigitalKnowledgeSource(req *types.SaveDigitalKnowledgeSourceReq) (resp *types.SaveDigitalKnowledgeSourceRes, err error) {
	// todo: add your logic here and delete this line

	return
}
