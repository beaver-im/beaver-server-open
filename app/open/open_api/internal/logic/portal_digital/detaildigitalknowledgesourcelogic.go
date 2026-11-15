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

type DetailDigitalKnowledgeSourceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 单个知识源详情
func NewDetailDigitalKnowledgeSourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailDigitalKnowledgeSourceLogic {
	return &DetailDigitalKnowledgeSourceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("DetailDigitalKnowledgeSource", ctx),
	}
}

func (l *DetailDigitalKnowledgeSourceLogic) DetailDigitalKnowledgeSource(req *types.DetailDigitalKnowledgeSourceReq) (resp *types.DetailDigitalKnowledgeSourceRes, err error) {
	// todo: add your logic here and delete this line

	return
}
