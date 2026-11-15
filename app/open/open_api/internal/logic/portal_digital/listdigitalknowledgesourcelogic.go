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

type ListDigitalKnowledgeSourceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 知识源列表（后端实体）
func NewListDigitalKnowledgeSourceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDigitalKnowledgeSourceLogic {
	return &ListDigitalKnowledgeSourceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ListDigitalKnowledgeSource", ctx),
	}
}

func (l *ListDigitalKnowledgeSourceLogic) ListDigitalKnowledgeSource(req *types.ListDigitalKnowledgeSourceReq) (resp *types.ListDigitalKnowledgeSourceRes, err error) {
	// todo: add your logic here and delete this line

	return
}
