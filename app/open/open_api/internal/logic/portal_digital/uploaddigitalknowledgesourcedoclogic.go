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

type UploadDigitalKnowledgeSourceDocLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 本地文件上传到知识源（docx/xlsx 解析正文后建 file 文档）
func NewUploadDigitalKnowledgeSourceDocLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadDigitalKnowledgeSourceDocLogic {
	return &UploadDigitalKnowledgeSourceDocLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("UploadDigitalKnowledgeSourceDoc", ctx),
	}
}

func (l *UploadDigitalKnowledgeSourceDocLogic) UploadDigitalKnowledgeSourceDoc(req *types.UploadDigitalKnowledgeSourceDocReq) (resp *types.UploadDigitalKnowledgeSourceDocRes, err error) {
	// todo: add your logic here and delete this line

	return
}
