// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PermissionTreeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPermissionTreeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PermissionTreeLogic {
	return &PermissionTreeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PermissionTreeLogic) PermissionTree() (resp *types.PermissionTreeResponse, err error) {
	// Query all permissions bypassing cache for full table scan
	var allPerms []model.KfAdminPermission
	query := "SELECT * FROM kf_admin_permission ORDER BY sort ASC"
	err = l.svcCtx.SqlConn.QueryRows(&allPerms, query)
	if err != nil {
		l.Errorf("PermissionTree query permissions failed: %v", err)
		return nil, err
	}

	// Build a map from id to PermissionInfo pointer for O(1) parent lookup
	permMap := make(map[int64]*types.PermissionInfo)
	var roots []*types.PermissionInfo

	for _, p := range allPerms {
		info := &types.PermissionInfo{
			Id:        int64(p.Id),
			Name:      p.Name,
			Code:      p.Code,
			ParentId:  int64(p.ParentId),
			Sort:      int(p.Sort),
			Type:      int(p.Type),
			Path:      p.Path,
			Component: p.Component,
			Icon:      p.Icon,
			Hidden:    int(p.Hidden),
			Status:    int(p.Status),
			Children:  []types.PermissionInfo{},
		}
		permMap[int64(p.Id)] = info
		if p.ParentId == 0 {
			roots = append(roots, info)
		}
	}

	// Attach children to their parents
	for _, info := range permMap {
		if info.ParentId > 0 {
			if parent, ok := permMap[info.ParentId]; ok {
				parent.Children = append(parent.Children, *info)
			}
		}
	}

	// Build result slice
	result := make([]types.PermissionInfo, 0, len(roots))
	for _, r := range roots {
		result = append(result, *r)
	}

	return &types.PermissionTreeResponse{
		Code: 0,
		Msg:  "success",
		Data: result,
	}, nil
}
