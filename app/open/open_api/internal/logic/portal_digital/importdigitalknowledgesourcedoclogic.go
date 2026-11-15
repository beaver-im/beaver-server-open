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

type ImportDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 导入在线文档到知识源（粘贴海狸内部地址）
func NewImportDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImportDigitalKnowledgeSourceDocLogic {
	return &ImportDigitalKnowledgeSourceDocLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ImportDigitalKnowledgeSourceDoc", ctx),
	}
}

func (l *ImportDigitalKnowledgeSourceDocLogic) ImportDigitalKnowledgeSourceDoc(req *types.ImportDigitalKnowledgeSourceDocReq) (resp *types.ImportDigitalKnowledgeSourceDocRes, err error) {
	// todo: add your logic here and delete this line

	return
}
