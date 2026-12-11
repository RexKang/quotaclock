package collector

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/RexKang/quotaclock/internal/config"
	"github.com/RexKang/quotaclock/internal/logx"
)

// OutboundTimeout 出站超时：连接与总时长均 25s（PRD §5，沿用 v0.1 代理值）。
// 变量以便测试注入（C-col-07 用短超时验证超时→NETWORK 分类路径）。
var OutboundTimeout = 25 * time.Second

// maxBodyBytes 出站响应体读取上限（防异常上游拖爆内存）。
const maxBodyBytes = 16 << 20

// Client 出站客户端：UA=QuotaClock/<version>，超时 25s，请求头构造见 §7.6。
type Client struct {
	HTTP    *http.Client
	Version string
}

// NewClient 构造默认出站客户端。
func NewClient(version string) *Client {
	return &Client{HTTP: &http.Client{Timeout: OutboundTimeout}, Version: version}
}

// BuildURL URL 拼接 = 字符串 trim 拼接（D-14：不用 url.Join，避免丢 base 路径前缀）；
// path 含 ?query 原样保留。
func BuildURL(base, path string) string {
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
}

// FetchOnce 对 provider 的单个 path 发起 GET 并分类。
// 鉴权：当前四个内置平台统一 Bearer（Authorization: Bearer <token>）。
// （历史上的 auth_style=cookie 分支已随「没有 cookie 平台」移除；若将来某平台需要
// 非 Bearer 方式，在此扩展并同步 platform.go 的预设声明。）
// extra_headers 最后合并、可覆盖默认头（S2）。
func (c *Client) FetchOnce(ctx context.Context, p *config.RuntimeProvider, path string) Classified {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BuildURL(p.BaseURL, path), nil)
	if err != nil {
		return ClassifyTransport(err)
	}
	req.Header.Set("User-Agent", "QuotaClock/"+c.Version)
	req.Header.Set("Accept", "application/json")

	// 本地文件凭据平台：token 现读、代理钉死（codex 单一真源，fail-closed）。
	client := c.HTTP
	token := p.Token
	if p.TokenFile != "" {
		t, err := ReadLocalToken(p.TokenFile, p.TokenJSONPath)
		if err != nil {
			return Classified{Class: ClassClientErr, Message: msgLocalTokenUnreadable + "：" + err.Error()}
		}
		token = t
		proxy, err := ReadEnvProxy(p.ProxyEnvFile)
		if err != nil {
			return Classified{Class: ClassClientErr, Message: msgProxyMissing + "（" + err.Error() + "）"}
		}
		client = &http.Client{
			Timeout:   OutboundTimeout,
			Transport: &http.Transport{Proxy: http.ProxyURL(proxy)},
		}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range p.ExtraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return ClassifyTransport(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return ClassifyTransport(err)
	}
	cl := ClassifyHTTP(resp.StatusCode, resp.Header, body)
	if cl.Class == ClassTokenInvalid && p.TokenFile != "" {
		cl.Message = msgLocalTokenExpired
	}
	logx.Debugf("fetch %s%s → %s (%d)", p.ID, path, cl.Class, resp.StatusCode)
	return cl
}
