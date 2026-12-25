package common

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/goai"

	"hotgo/internal/consts"
	"hotgo/internal/library/captcha"
	"hotgo/internal/service"
	"hotgo/utility/simple"
)

var swaggerRenderedUI string

type sCommon struct{}

func NewCommon() *sCommon {
	return &sCommon{}
}

func init() {
	service.RegisterCommon(NewCommon())
}

// BindSwaggerDoc 给接口文档加上访问密码，并切换为便于搜索和调试的文档界面
func (s *sCommon) BindSwaggerDoc(ctx context.Context, server *ghttp.Server) {
	adminPrefix := simple.RouterPrefix(ctx, consts.AppAdmin)
	loginPath := adminPrefix + "/site/accountLogin"
	infoPath := adminPrefix + "/member/info"
	swaggerRenderedUI = strings.NewReplacer(
		"{LoginPath}", loginPath,
		"{InfoPath}", infoPath,
		"{LoginHash}", swaggerMethodSlug("post", loginPath),
		"{InfoHash}", swaggerMethodSlug("get", infoPath),
	).Replace(swaggerUITemplate)
	server.SetSwaggerUITemplate(swaggerRenderedUI)
	swaggerPath := g.Cfg().MustGet(ctx, "server.swaggerPath").String()
	openApiPath := g.Cfg().MustGet(ctx, "server.openapiPath").String()
	if swaggerPath != "" {
		server.BindHookHandler(swaggerPath, ghttp.HookBeforeServe, s.serveSwaggerDoc)
		server.BindHookHandler(swaggerPath+"/*", ghttp.HookBeforeServe, s.serveSwaggerDoc)
	}
	if openApiPath != "" {
		server.BindHookHandler(openApiPath, ghttp.HookBeforeServe, s.serveSwaggerDoc)
	}
}

// serveSwaggerDoc 校验文档密码，通过后输出文档
func (s *sCommon) serveSwaggerDoc(r *ghttp.Request) {
	password := g.Cfg().MustGet(r.Context(), "server.swaggerPassword", "hotgo").String()
	if password == "" {
		s.serveSwaggerAuthed(r)
		return
	}

	expectSum := sha256.Sum256([]byte(password))
	expect := hex.EncodeToString(expectSum[:])
	if subtle.ConstantTimeCompare([]byte(r.Cookie.Get("hg_doc_auth", "").String()), []byte(expect)) == 1 {
		s.serveSwaggerAuthed(r)
		return
	}

	tip := ""
	if r.Method == http.MethodPost {
		if !captcha.Verify(r.GetForm("cid", "").String(), r.GetForm("code", "").String()) {
			tip = `<p class="err">验证码错误</p>`
		} else {
			gotSum := sha256.Sum256([]byte(r.GetForm("access", "").String()))
			got := hex.EncodeToString(gotSum[:])
			if subtle.ConstantTimeCompare([]byte(got), []byte(expect)) == 1 {
				r.Cookie.SetCookie("hg_doc_auth", expect, r.Server.GetCookieDomain(), "/", 30*24*time.Hour, ghttp.CookieOptions{
					HttpOnly: true,
					SameSite: http.SameSiteLaxMode,
				})
				r.Response.Header().Set("Location", r.URL.Path)
				r.Response.WriteHeader(http.StatusFound)
				r.ExitAll()
			}
			tip = `<p class="err">密码不正确</p>`
		}
	}

	if r.URL.Path == g.Cfg().MustGet(r.Context(), "server.openapiPath").String() {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.ExitAll()
	}

	s.writeSwaggerPasswordPage(r, tip)
}

// writeSwaggerPasswordPage 输出文档访问密码页，并带上图形验证码
func (s *sCommon) writeSwaggerPasswordPage(r *ghttp.Request, tip string) {
	captchaType := consts.CaptchaTypeString
	if loginConf, err := service.SysConfig().GetLogin(r.Context()); err == nil && loginConf != nil && loginConf.CaptchaType > 0 {
		captchaType = loginConf.CaptchaType
	}
	cid, base64 := captcha.Generate(r.Context(), captchaType)
	r.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	r.Response.Header().Set("Cache-Control", "no-store")
	r.Response.Write(fmt.Sprintf(swaggerPasswordPage, html.EscapeString(cid), html.EscapeString(base64), tip))
	r.ExitAll()
}

// serveSwaggerAuthed 密码校验通过后输出文档页面或 OpenAPI 内容
func (s *sCommon) serveSwaggerAuthed(r *ghttp.Request) {
	openApiPath := g.Cfg().MustGet(r.Context(), "server.openapiPath").String()
	swaggerPath := g.Cfg().MustGet(r.Context(), "server.swaggerPath").String()
	if openApiPath != "" && r.URL.Path == openApiPath {
		s.writeSwaggerSpec(r)
		return
	}
	if swaggerPath != "" && (r.URL.Path == swaggerPath || r.URL.Path == swaggerPath+"/") {
		s.writeSwaggerUI(r)
	}
}

// writeSwaggerUI 输出接口文档页面
func (s *sCommon) writeSwaggerUI(r *ghttp.Request) {
	html := swaggerRenderedUI
	if html == "" {
		html = swaggerUITemplate
	}
	html = strings.ReplaceAll(html, "{SwaggerUIDocUrl}", g.Cfg().MustGet(r.Context(), "server.openapiPath").String())
	r.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	r.Response.Header().Set("Cache-Control", "no-store")
	r.Response.Write(html)
	r.ExitAll()
}

// writeSwaggerSpec 输出文档，并去掉首页、同时支持 GET/POST 时的 GET，以及与根路径重复的 /home 路径
func (s *sCommon) writeSwaggerSpec(r *ghttp.Request) {
	oai := r.Server.GetOpenApi()
	if oai == nil {
		r.Response.WriteStatus(http.StatusNotFound)
		r.ExitAll()
	}
	homePrefix := simple.RouterPrefix(r.Context(), consts.AppHome)
	paths := make(goai.Paths, len(oai.Paths))
	for path, item := range oai.Paths {
		if path == "/" {
			continue
		}
		if homePrefix != "" && homePrefix != "/" {
			bare := ""
			if path == homePrefix {
				bare = "/"
			} else if strings.HasPrefix(path, homePrefix+"/") {
				bare = path[len(homePrefix):]
			}
			if bare != "" {
				if _, ok := oai.Paths[bare]; ok {
					continue
				}
			}
		}
		if item.Get != nil && item.Post != nil {
			item.Get = nil
		}
		paths[path] = item
	}
	n := 0
	for _, p := range paths {
		ops := []*goai.Operation{p.Connect, p.Delete, p.Get, p.Head, p.Options, p.Patch, p.Post, p.Put, p.Trace}
		for _, op := range ops {
			if op != nil {
				n++
			}
		}
	}
	doc := *oai
	doc.Paths = paths
	doc.Info = goai.Info{
		Title:   "HotGo 接口文档",
		Version: consts.VersionApp,
		Description: fmt.Sprintf("系统版本：%s\n\n收录接口：%d 个\n\n当前时间：%s",
			consts.VersionApp, n, time.Now().Format("2006-01-02 15:04:05")),
	}
	r.Response.WriteJson(doc)
	r.ExitAll()
}

// swaggerMethodSlug 按 RapiDoc 的规则生成接口锚点
func swaggerMethodSlug(method, path string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range path {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if b.Len() > 0 && !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.ToLower(method) + "-" + strings.Trim(b.String(), "-")
}

const swaggerPasswordPage = `<!DOCTYPE html>
<html lang="zh-cmn-Hans">
<head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>HotGo 接口文档</title>
<style>
html, body { height: 100%%; margin: 0; }
body { font-family: Helvetica Neue, Helvetica, PingFang SC, Hiragino Sans GB, Microsoft YaHei, "\5FAE\8F6F\96C5\9ED1", Arial, sans-serif; line-height: 1.5; color: #515a6e; font-size: 14px; background-color: #f7f7f7; }
.view-account { display: flex; flex-direction: column; height: 100vh; overflow: auto; }
.view-account-container { flex: 1; padding: 62px 12px; max-width: 484px; min-width: 320px; margin: 0 auto; }
.card { background: #fff; padding: 24px; }
.header { display: flex; align-items: center; justify-content: center; }
.account-logo { width: 42px; height: 42px; margin-right: 8px; }
.title { font-size: 26px; color: #2d8cf0; }
form { padding-top: 24px; }
input { width: 100%%; box-sizing: border-box; height: 40px; padding: 0 12px; border: 1px solid #e0e0e6; border-radius: 3px; font-size: 14px; color: #515a6e; outline: none; }
input:focus { border-color: #2d8cf0; }
.captcha { display: flex; margin-top: 16px; }
.captcha input { flex: 1; }
.captcha img { width: 100px; height: 40px; margin-left: 8px; cursor: pointer; border: 1px solid #e0e0e6; border-radius: 3px; }
button { margin-top: 24px; width: 100%%; height: 40px; border: 0; border-radius: 3px; background: #2d8cf0; color: #fff; font-size: 14px; cursor: pointer; }
button:hover { background: #57a3f3; }
.err { margin: 12px 0 0; color: #d03050; font-size: 13px; }
</style>
</head>
<body>
<div class="view-account">
  <div class="view-account-container">
    <div class="card">
      <div class="header">
        <img src="/resource/image/logo.png" class="account-logo" alt=""/>
        <span class="title">HotGo 接口文档</span>
      </div>
      <form method="post">
        <input type="password" name="access" placeholder="访问密码" autofocus autocomplete="off"/>
        <div class="captcha">
          <input type="text" name="code" placeholder="验证码" autocomplete="off"/>
          <input type="hidden" name="cid" value="%s"/>
          <img src="%s" alt="点击刷新" onclick="location.reload()"/>
        </div>
        <button type="submit">进入</button>
        %s
      </form>
    </div>
  </div>
</div>
</body>
</html>`

const swaggerUITemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<title>HotGo 接口文档</title>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
body { margin: 0; padding: 0; }
rapi-doc { width: 100%; height: 100vh; }
.auth-guide { margin: 4px 0 8px; color: #1f2329; font-size: 14px; line-height: 1.75; max-width: 760px; }
.auth-guide p { margin: 0 0 8px; }
.auth-guide ol { margin: 0; padding-left: 20px; }
.auth-guide li { margin: 0 0 8px; }
.auth-guide code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13px; background: #f4f6f8; padding: 1px 4px; border-radius: 4px; }
.auth-guide a { color: #2d8cf0; text-decoration: none; }
</style>
<script type="module" src="/resource/js/rapidoc-min.js"></script>
</head>
<body>
<rapi-doc
	render-style="focused"
	theme="light"
	primary-color="#2d8cf0"
	heading-text="HotGo 接口文档"
	schema-style="tree"
	schema-expand-level="1"
	show-components="false"
	show-method-in-nav-bar="as-colored-block"
	nav-item-spacing="compact"
	allow-search="true"
	allow-advanced-search="true"
	allow-try="true"
	show-curl-before-try="true"
	allow-authentication="true"
	persist-auth="true"
	allow-server-selection="true"
	allow-spec-url-load="false"
	allow-spec-file-load="false"
	allow-spec-file-download="true"
	fill-request-fields-with-example="true"
>
	<div slot="auth" class="auth-guide">
		<p>大部分后台接口要先登录拿到 JWT 令牌，再放到请求头里使用。登录接口本身不用带令牌。</p>
		<p>请求头：<code>Authorization: Bearer {token}</code></p>
		<ol>
			<li>打开 <a href="#{LoginHash}">账号登录</a> <code>POST {LoginPath}</code>，提交用户名和密码。响应里的 <code>data.token</code> 就是 JWT 令牌。</li>
			<li>之后访问后台接口时，请求头带上 <code>Authorization: Bearer {token}</code>。</li>
			<li>打开 <a href="#{InfoHash}">获取登录用户信息</a> <code>GET {InfoPath}</code>，可以拿到当前登录人的 <code>username</code>、<code>realName</code>、<code>avatar</code>、<code>mobile</code>、<code>balance</code> 等信息。</li>
		</ol>
	</div>
</rapi-doc>
<script>
(function () {
	var textMap = {
		"Filter": "筛选",
		"SEARCH": "搜索",
		"Search": "搜索",
		"CLEAR": "清除",
		"API Servers": "接口服务",
		"API Server": "接口服务",
		"Authentication": "鉴权",
		"Authorization": "鉴权",
		"OPERATIONS": "接口列表",
		"COMPONENTS": "模型",
		"Server variables": "服务变量",
		"Request": "请求",
		"Response": "响应",
		"Callback request": "回调请求",
		"Request Body": "请求体",
		"Authorization Header": "请求头",
		"EXAMPLE": "示例",
		"SCHEMA": "结构",
		"FILL EXAMPLE": "填入示例",
		"TRY": "调试",
		"TRYING...": "请求中...",
		"CLEAR RESPONSE": "清空响应",
		"API Path": "接口路径",
		"API Description": "接口说明",
		"API Parameters": "接口参数",
		"Request Body Parameters": "请求体参数",
		"Response Description": "响应说明",
		"No API key applied": "尚未填入 JWT 令牌",
		"Key Applied": "已填写",
		"Required scopes:": "所需权限：",
		"Download OpenAPI spec": "下载接口文档",
		"View OpenAPI spec (New Tab)": "新窗口查看文档",
		"Expand all": "全部展开",
		"Collapse all": "全部收起"
	};
	var placeholderMap = {
		"Filter": "筛选接口",
		"search text...": "搜索内容",
		"Spec URL": "文档地址",
		"api-token": "密钥",
		"username": "用户名",
		"password": "密码"
	};
	var seen = new WeakSet();
	var scheduled = false;
	var rootEl = null;
	function translateNode(node) {
		var raw = node.nodeValue;
		if (!raw) return;
		var text = raw.trim();
		if (textMap[text]) {
			node.nodeValue = raw.replace(text, textMap[text]);
			return;
		}
		if (text.indexOf("SELECTED:") === 0) {
			node.nodeValue = "当前：" + text.slice(9).replace(/^\s*none\s*$/, "无");
			return;
		}
		if (text.indexOf("Response Status:") === 0) {
			node.nodeValue = "响应状态：" + text.slice(16);
		}
	}
	function walk(root) {
		if (!root) return;
		var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
		var node;
		while ((node = walker.nextNode())) translateNode(node);
		var nodes = root.querySelectorAll("*");
		for (var i = 0; i < nodes.length; i++) {
			var el = nodes[i];
			if (el.placeholder && placeholderMap[el.placeholder]) el.placeholder = placeholderMap[el.placeholder];
			if (el.title && textMap[el.title]) el.title = textMap[el.title];
			if (el.shadowRoot) {
				watch(el.shadowRoot);
				walk(el.shadowRoot);
			}
		}
	}
	function schedule() {
		if (scheduled || !rootEl || !rootEl.shadowRoot) return;
		scheduled = true;
		requestAnimationFrame(function () {
			scheduled = false;
			walk(rootEl.shadowRoot);
		});
	}
	function watch(root) {
		if (!root || seen.has(root)) return;
		seen.add(root);
		new MutationObserver(schedule).observe(root, { childList: true, subtree: true, characterData: true });
	}
	function boot() {
		rootEl = document.querySelector("rapi-doc");
		if (!rootEl || !rootEl.shadowRoot) {
			setTimeout(boot, 50);
			return;
		}
		if (!rootEl.getAttribute("spec-url")) {
			rootEl.setAttribute("spec-url", "{SwaggerUIDocUrl}");
		}
		if (!rootEl.shadowRoot.getElementById("auth-guide-style")) {
			var style = document.createElement("style");
			style.id = "auth-guide-style";
			style.textContent = "#auth .auth-status{display:none}";
			rootEl.shadowRoot.appendChild(style);
		}
		watch(rootEl.shadowRoot);
		schedule();
	}
	boot();
})();
</script>
</body>
</html>`
