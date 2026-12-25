// Package sys
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package sys

import (
	"context"
	"fmt"
	"hotgo/internal/consts"
	"hotgo/internal/dao"
	"hotgo/internal/library/contexts"
	"hotgo/internal/library/hgorm/handler"
	"hotgo/internal/library/hgorm/hook"
	"hotgo/internal/library/location"
	"hotgo/internal/library/queue"
	"hotgo/internal/model/entity"
	"hotgo/internal/model/input/form"
	"hotgo/internal/model/input/sysin"
	"hotgo/internal/service"
	"hotgo/utility/convert"
	"hotgo/utility/excel"
	"hotgo/utility/simple"
	"hotgo/utility/useragent"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysLoginLog struct{}

func NewSysLoginLog() *sSysLoginLog {
	return &sSysLoginLog{}
}

func init() {
	service.RegisterSysLoginLog(NewSysLoginLog())
}

// Model 登录日志Orm模型
func (s *sSysLoginLog) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysLoginLog.Ctx(ctx), option...)
}

// List 获取登录日志列表
func (s *sSysLoginLog) List(ctx context.Context, in *sysin.LoginLogListInp) (list []*sysin.LoginLogListModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 查询状态
	if in.Status > 0 {
		mod = mod.Where(dao.SysLoginLog.Columns().Status, in.Status)
	}

	// 查询登录时间
	if len(in.LoginAt) == 2 {
		mod = mod.WhereBetween(dao.SysLoginLog.Columns().LoginAt, in.LoginAt[0], in.LoginAt[1])
	}

	// 查询IP地址
	if in.LoginIp != "" {
		mod = mod.Where(dao.SysLoginLog.Columns().LoginIp, in.LoginIp)
	}

	// 用户名
	if in.Username != "" {
		mod = mod.Where(dao.SysLoginLog.Columns().Username, in.Username)
	}

	totalCount, err = mod.Clone().Count()
	if err != nil || totalCount == 0 {
		return
	}

	if err = mod.Fields(sysin.LoginLogListModel{}).Hook(hook.CityLabel).Page(in.Page, in.PerPage).OrderDesc(dao.SysLoginLog.Columns().Id).Scan(&list); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return list, totalCount, err
	}

	for _, v := range list {
		if v.Response.Contains("token") {
			v.Response.Set("token", "******")
		}
		v.Os = useragent.GetOs(v.UserAgent)
		v.Browser = useragent.GetBrowser(v.UserAgent)
	}
	return
}

// View 获取指定登录日志
func (s *sSysLoginLog) View(ctx context.Context, in *sysin.LoginLogViewInp) (res *sysin.LoginLogViewModel, err error) {
	if err = s.Model(ctx).Hook(hook.CityLabel).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.Wrap(err, consts.ErrorORM)
		return
	}
	return
}

// Export 导出登录日志
func (s *sSysLoginLog) Export(ctx context.Context, in *sysin.LoginLogListInp) (err error) {
	list, totalCount, err := s.List(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := convert.GetEntityDescTags(sysin.LoginLogExportModel{})
	if err != nil {
		return
	}

	var (
		fileName  = "导出登录日志-" + gctx.CtxId(ctx)
		sheetName = fmt.Sprintf("索引条件共%v行,共%v页,当前导出是第%v页,本页共%v行", totalCount, form.CalPageCount(totalCount, in.PerPage), in.Page, len(list))
		exports   []sysin.LoginLogExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		return
	}

	err = excel.ExportByStructs(ctx, tags, exports, fileName, sheetName)
	return
}

// Delete 删除登录日志
func (s *sSysLoginLog) Delete(ctx context.Context, in *sysin.LoginLogDeleteInp) (err error) {
	_, err = s.Model(ctx).WherePri(in.Id).Delete()
	return
}

// Push 推送登录日志。
func (s *sSysLoginLog) Push(ctx context.Context, in *sysin.LoginLogPushInp) {
	if in == nil {
		in = new(sysin.LoginLogPushInp)
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		g.Log().Warningf(ctx, "ctx not http request")
		return
	}

	// 请求结束后上下文和 Request 可能失效，先把写日志需要的数据拷出来
	snapshot := sysin.LoginLogSnapshot{
		ReqId:      gctx.CtxId(ctx),
		Username:   in.Username,
		Err:        in.Err,
		ClientIp:   location.GetClientIp(r),
		UserAgent:  r.UserAgent(),
		Url:        r.URL.Path,
		Method:     r.Method,
		PostData:   loginLogPostData(ctx, r),
		HeaderData: loginLogHeaderData(r),
		LoginAt:    gtime.Now(),
	}
	if in.Response != nil {
		copied := *in.Response
		copied.Token = ""
		snapshot.Response = &copied
	}

	asyncCtx := gctx.NeverDone(ctx)
	simple.SafeGo(asyncCtx, func(ctx context.Context) {
		s.pushLoginLog(ctx, snapshot)
	})
}

func (s *sSysLoginLog) pushLoginLog(ctx context.Context, snapshot sysin.LoginLogSnapshot) {
	ipData, err := location.GetLocation(ctx, snapshot.ClientIp)
	if err != nil || ipData == nil {
		ipData = new(location.IpLocationData)
	}

	var models entity.SysLoginLog
	models.ReqId = snapshot.ReqId
	models.Username = snapshot.Username
	models.LoginAt = snapshot.LoginAt
	models.LoginIp = snapshot.ClientIp
	models.UserAgent = snapshot.UserAgent
	models.ProvinceId = ipData.ProvinceCode
	models.CityId = ipData.CityCode
	models.Status = consts.StatusEnabled
	models.Url = snapshot.Url
	models.Method = snapshot.Method
	models.PostData = snapshot.PostData
	models.HeaderData = snapshot.HeaderData
	models.Response = gjson.New(consts.NilJsonToString)

	if snapshot.Response != nil {
		models.MemberId = snapshot.Response.Id
		if snapshot.Response.Username != "" {
			models.Username = snapshot.Response.Username
		}
		models.Response = gjson.New(snapshot.Response)
	}

	if snapshot.Err != nil {
		models.Status = consts.StatusDisable
		models.ErrMsg = snapshot.Err.Error()
		models.ErrorCode = -1
	}

	if err = queue.Push(consts.QueueLoginLogTopic, models); err != nil {
		g.Log().Warningf(ctx, "push LoginLog err:%+v, models:%v", err, gjson.New(models).String())
	}
}

// loginLogPostData 提取登录请求参数，并隐藏密码、手机号、验证码等敏感字段
func loginLogPostData(ctx context.Context, r *ghttp.Request) *gjson.Json {
	postData := gjson.New(consts.NilJsonToString)
	if mctx := contexts.Get(ctx); mctx != nil {
		if body, ok := mctx.Data["request.body"].(*gjson.Json); ok && body != nil {
			postData = body
		}
	}
	if postData.IsNil() || len(postData.Map()) == 0 {
		return gjson.New(consts.NilJsonToString)
	}
	service.SysLog().HideSensitiveLogFields(postData)
	return postData
}

// loginLogHeaderData 提取登录请求头，并移除令牌、Cookie 等敏感头
func loginLogHeaderData(r *ghttp.Request) *gjson.Json {
	headerData := gjson.New(consts.NilJsonToString)
	if reqHeadersBytes, _ := gjson.New(r.Header).MarshalJSON(); len(reqHeadersBytes) > 0 {
		headerData = gjson.New(reqHeadersBytes)
	}
	headerData.MustRemove("Authorization")
	headerData.MustRemove("authorization")
	headerData.MustRemove("Cookie")
	headerData.MustRemove("cookie")
	headerData.MustRemove("Sec-WebSocket-Protocol")
	headerData.MustRemove("sec-websocket-protocol")
	return headerData
}

// RealWrite 真实写入
func (s *sSysLoginLog) RealWrite(ctx context.Context, models entity.SysLoginLog) (err error) {
	_, err = dao.SysLoginLog.Ctx(ctx).Data(models).OmitEmptyData().Insert()
	return
}
