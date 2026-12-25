// Package treetable
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package treetable

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/addons/hgexample/model/input/sysin"
	"hotgo/internal/model/input/form"
)

// ListReq 查询列表
type ListReq struct {
	g.Meta `path:"/treeTable/list" method:"get" tags:"功能案例" summary:"获取树表例子列表"`
	sysin.TreeTableListInp
}

type ListRes struct {
	form.PageRes
	List []*sysin.TreeTableListModel `json:"list"   dc:"数据列表"`
}

// ExportReq 导出列表
type ExportReq struct {
	g.Meta `path:"/treeTable/export" method:"post" tags:"功能案例" summary:"导出树表例子列表"`
	sysin.TableListInp
}

type ExportRes struct{}

// ViewReq 获取信息
type ViewReq struct {
	g.Meta `path:"/treeTable/view" method:"get" tags:"功能案例" summary:"获取树表例子详情"`
	sysin.TableViewInp
}

type ViewRes struct {
	*sysin.TableViewModel
}

// EditReq 修改/新增
type EditReq struct {
	g.Meta `path:"/treeTable/edit" method:"post" tags:"功能案例" summary:"修改/新增树表例子"`
	sysin.TableEditInp
}

type EditRes struct{}

// DeleteReq 删除
type DeleteReq struct {
	g.Meta `path:"/treeTable/delete" method:"post" tags:"功能案例" summary:"删除树表例子"`
	sysin.TableDeleteInp
}

type DeleteRes struct{}

// MaxSortReq 最大排序
type MaxSortReq struct {
	g.Meta `path:"/treeTable/maxSort" method:"get" tags:"功能案例" summary:"树表例子最大排序"`
	sysin.TableMaxSortInp
}

type MaxSortRes struct {
	*sysin.TableMaxSortModel
}

// StatusReq 更新状态
type StatusReq struct {
	g.Meta `path:"/treeTable/status" method:"post" tags:"功能案例" summary:"更新树表例子状态"`
	sysin.TableStatusInp
}

type StatusRes struct{}

// SwitchReq 更新开关状态
type SwitchReq struct {
	g.Meta `path:"/treeTable/switch" method:"post" tags:"功能案例" summary:"更新树表例子开关"`
	sysin.TableSwitchInp
}

type SwitchRes struct{}

// SelectReq 树形选项
type SelectReq struct {
	g.Meta `path:"/treeTable/select" method:"get" tags:"功能案例" summary:"获取树表例子选项"`
}

type SelectRes struct {
	List []*sysin.TableTree `json:"list"   dc:"数据列表"`
}
