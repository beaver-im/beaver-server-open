package developer

import (
	"context"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "github.com/beaver-im/beaver-server-open/pkg/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type FilePreviewLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// Portal 文件预览（透传主站 asset）
func NewFilePreviewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePreviewLogic {
	return &FilePreviewLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("FilePreview", ctx),
	}
}

func (l *FilePreviewLogic) FilePreview(req *types.FilePreviewReq) (resp *types.FilePreviewRes, err error) {
	// todo: add your logic here and delete this line

	return
}
