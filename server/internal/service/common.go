// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"hotgo/internal/model/input/commonin"
	"hotgo/internal/model/input/sysin"

	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	ICommon interface {
		// BindSwaggerDoc 给接口文档加上访问密码，并切换为便于搜索和调试的文档界面
		BindSwaggerDoc(ctx context.Context, server *ghttp.Server)
	}
	ICommonUpload interface {
		// UploadFile 上传文件
		UploadFile(ctx context.Context, uploadType string, file *ghttp.UploadFile) (res *sysin.AttachmentListModel, err error)
		// CheckMultipart 检查文件分片
		CheckMultipart(ctx context.Context, in *sysin.CheckMultipartInp) (res *sysin.CheckMultipartModel, err error)
		// UploadPart 上传分片
		UploadPart(ctx context.Context, in *sysin.UploadPartInp) (res *sysin.UploadPartModel, err error)
		// ImageTransferStorage 图片链接转存
		ImageTransferStorage(ctx context.Context, in *sysin.ImageTransferStorageInp) (res *sysin.ImageTransferStorageModel, err error)
	}
	ICommonWechat interface {
		// Authorize 微信用户授权
		Authorize(ctx context.Context, in *commonin.WechatAuthorizeInp) (res *commonin.WechatAuthorizeModel, err error)
		AuthorizeCall(ctx context.Context, in *commonin.WechatAuthorizeCallInp) (res *commonin.WechatAuthorizeCallModel, err error)
		// GetOpenId 从缓存中获取临时openid
		GetOpenId(ctx context.Context) (openId string, err error)
		GetCacheKey(typ string, ak string) string
		// CleanTempMap 清理临时map
		CleanTempMap(ctx context.Context)
	}
)

var (
	localCommon       ICommon
	localCommonUpload ICommonUpload
	localCommonWechat ICommonWechat
)

func Common() ICommon {
	if localCommon == nil {
		panic("implement not found for interface ICommon, forgot register?")
	}
	return localCommon
}

func RegisterCommon(i ICommon) {
	localCommon = i
}

func CommonUpload() ICommonUpload {
	if localCommonUpload == nil {
		panic("implement not found for interface ICommonUpload, forgot register?")
	}
	return localCommonUpload
}

func RegisterCommonUpload(i ICommonUpload) {
	localCommonUpload = i
}

func CommonWechat() ICommonWechat {
	if localCommonWechat == nil {
		panic("implement not found for interface ICommonWechat, forgot register?")
	}
	return localCommonWechat
}

func RegisterCommonWechat(i ICommonWechat) {
	localCommonWechat = i
}
