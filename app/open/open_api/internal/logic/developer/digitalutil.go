/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * beaver-server-header-v1
 */

package developer

import (
	"context"
	"errors"
	"fmt"

	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/svc"
	"github.com/beaver-im/beaver-server-open/app/open/open_api/internal/types"
	digitalmodels "github.com/beaver-im/beaver-server-open/app/open/open_models/digital"
	server "github.com/beaver-im/beaver-server-open/remote/server"
	servertype "github.com/beaver-im/beaver-server-open/types/remote/server"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func maskDigitalSecret(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 16 {
		return "****"
	}
	return secret[:8] + "****" + secret[len(secret)-8:]
}

func loadOwnedDigital(db *gorm.DB, ownerID, digitalID string) (*digitalmodels.OpenDigital, error) {
	if digitalID == "" {
		return nil, errors.New("digitalId 不能为空")
	}
	var partner digitalmodels.OpenDigital
	if err := db.Where("digital_id = ? AND owner_id = ?", digitalID, ownerID).First(&partner).Error; err != nil {
		return nil, errors.New("数字伙伴不存在或无权限")
	}
	return &partner, nil
}

func loadDigitalAdminIDs(db *gorm.DB, digitalID string) []string {
	return loadDigitalMemberIDs(db, digitalID, digitalmodels.DigitalMemberRoleAdmin)
}

func loadDigitalViewerIDs(db *gorm.DB, digitalID string) []string {
	return loadDigitalMemberIDs(db, digitalID, digitalmodels.DigitalMemberRoleViewer)
}

func loadDigitalMemberIDs(db *gorm.DB, digitalID, role string) []string {
	var rows []digitalmodels.OpenDigitalMember
	_ = db.Where("digital_id = ? AND role = ?", digitalID, role).Find(&rows).Error
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.UserID)
	}
	return ids
}

// syncDigitalMembers diff 增删指定 role 的成员：只删移除的、只加新增的，未变更的不动。
// ownerID 不入成员表（Owner 天然管理权）；空 ID 跳过。
func syncDigitalMembers(tx *gorm.DB, digitalID, role string, wantIDs []string, ownerID string) error {
	want := make(map[string]struct{}, len(wantIDs))
	for _, uid := range wantIDs {
		if uid == "" || uid == ownerID {
			continue
		}
		want[uid] = struct{}{}
	}

	var existing []digitalmodels.OpenDigitalMember
	if err := tx.Where("digital_id = ? AND role = ?", digitalID, role).Find(&existing).Error; err != nil {
		return err
	}
	have := make(map[string]struct{}, len(existing))
	for _, r := range existing {
		have[r.UserID] = struct{}{}
	}

	// 删除：有现无
	for uid := range have {
		if _, ok := want[uid]; !ok {
			if err := tx.Where("digital_id = ? AND user_id = ? AND role = ?", digitalID, uid, role).
				Delete(&digitalmodels.OpenDigitalMember{}).Error; err != nil {
				return err
			}
		}
	}
	// 新增：现有无
	for uid := range want {
		if _, ok := have[uid]; !ok {
			if err := tx.Create(&digitalmodels.OpenDigitalMember{DigitalID: digitalID, UserID: uid, Role: role}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func fillDigitalInfo(ctx context.Context, svcCtx *svc.ServiceContext, partner *digitalmodels.OpenDigital) types.DigitalInfo {
	info := types.DigitalInfo{
		DigitalID:   partner.DigitalID,
		UserID:      partner.UserID,
		Name:        partner.Name,
		Avatar:      partner.Avatar,
		Description: partner.Description,
		AgentID:     partner.AgentID,
		Runtime:     partner.Runtime,
		Visibility:  partner.Visibility,
		Status:      partner.Status,
		AdminIDs:    loadDigitalAdminIDs(svcCtx.DB, partner.DigitalID),
		ViewerIDs:   loadDigitalViewerIDs(svcCtx.DB, partner.DigitalID),
		CreatedAt:   partner.CreatedAt.Unix(),
		UpdatedAt:   partner.UpdatedAt.Unix(),
	}
	if partner.Runtime == digitalmodels.DigitalRuntimeExternal {
		info.DigitalKey = partner.DigitalKey
		info.DigitalSecret = maskDigitalSecret(partner.DigitalSecret)
	}
	// 展示信息以本地表为准（创建时还没有 IM 用户）。已申请工号后，若本地字段为空
	// （兼容存量回填的老数据），从 IM 侧补齐一次。
	if partner.UserID != "" && (info.Name == "" || info.Avatar == "" || info.Description == "") {
		if userRes, err := server.UserInfoApi(ctx, nil, &servertype.UserInfoReq{UserID: partner.UserID}); err == nil && userRes.UserInfo != nil {
			if info.Name == "" {
				info.Name = userRes.UserInfo.NickName
			}
			if info.Avatar == "" {
				info.Avatar = userRes.UserInfo.Avatar
			}
			if info.Description == "" {
				info.Description = userRes.UserInfo.Abstract
			}
		}
	}
	return info
}

func generateExternalCredentials() (digitalKey, digitalSecret string) {
	digitalKey = fmt.Sprintf("dig_%s", uuid.New().String()[:8])
	digitalSecret = uuid.New().String() + uuid.New().String()
	return digitalKey, digitalSecret
}
