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
	"math/rand"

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
		DigitalID:      partner.DigitalID,
		WorkID:         partner.WorkID,
		AgentID:        partner.AgentID,
		Runtime:        partner.Runtime,
		Visibility:     partner.Visibility,
		Status:         partner.Status,
		AdminIDs:       loadDigitalAdminIDs(svcCtx.DB, partner.DigitalID),
		ViewerIDs:      loadDigitalViewerIDs(svcCtx.DB, partner.DigitalID),
		CreatedAt:      partner.CreatedAt.Unix(),
		UpdatedAt:      partner.UpdatedAt.Unix(),
	}
	if partner.Runtime == digitalmodels.DigitalRuntimeExternal {
		info.DigitalKey = partner.DigitalKey
		info.DigitalSecret = maskDigitalSecret(partner.DigitalSecret)
	}
	if userRes, err := server.UserInfo(ctx, nil, &servertype.UserInfoReq{UserID: partner.DigitalID}); err == nil && userRes.UserInfo != nil {
		info.Name = userRes.UserInfo.NickName
		info.Avatar = userRes.UserInfo.Avatar
		info.Description = userRes.UserInfo.Abstract
	}
	return info
}

func generateExternalCredentials() (digitalKey, digitalSecret string) {
	digitalKey = fmt.Sprintf("dig_%s", uuid.New().String()[:8])
	digitalSecret = uuid.New().String() + uuid.New().String()
	return digitalKey, digitalSecret
}

// applyWorkID 分配一个未被占用的工号：DG + 6 位数字，冲突重试。
func applyWorkID(db *gorm.DB) (string, error) {
	for i := 0; i < 30; i++ {
		candidate := fmt.Sprintf("DG%06d", rand.Intn(1000000))
		var count int64
		if err := db.Model(&digitalmodels.OpenDigital{}).Where("work_id = ?", candidate).Count(&count).Error; err != nil {
			return "", errors.New("工号生成失败，请重试")
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return "", errors.New("工号生成失败，请重试")
}

// checkWorkIDAvailable 自定义工号时校验唯一：排除自己，被别人占用则拒绝。
func checkWorkIDAvailable(db *gorm.DB, workID, selfDigitalID string) error {
	var count int64
	if err := db.Model(&digitalmodels.OpenDigital{}).
		Where("work_id = ? AND digital_id <> ?", workID, selfDigitalID).
		Count(&count).Error; err != nil {
		return errors.New("工号校验失败，请重试")
	}
	if count > 0 {
		return errors.New("该工号已被占用")
	}
	return nil
}
