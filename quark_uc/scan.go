package quark

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/skip2/go-qrcode"
)

const (
	scanLoginPage = "https://su.quark.cn/4_eMHBJ"
	scanUA        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// 官网扫码登录 (获取完整 cookie 含 __puus)
// 流程: getToken -> 生成二维码 -> 轮询 getServiceTicket -> loginByScan 换取 cookie
// cookie 会话用纯字符串 d.ScanJar 手动维护 (和 PHP 版 web_scan_* 一致), 保证 httponly cookie 不丢失

var scanHTTPClient = &http.Client{Timeout: 30 * time.Second}

// 通用扫码 GET 请求 (带上会话 cookie, 响应后合并 Set-Cookie)
func (d *QuarkOrUC) scanGet(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", scanUA)
	req.Header.Set("Referer", "https://pan.quark.cn/")
	if d.ScanJar != "" {
		req.Header.Set("Cookie", d.ScanJar)
	}
	resp, err := scanHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	d.mergeScanCookies(resp.Header.Values("Set-Cookie"))
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

// 合并 Set-Cookie 进 d.ScanJar
func (d *QuarkOrUC) mergeScanCookies(setCookieValues []string) {
	cookies := parseSetCookie(setCookieValues)
	if len(cookies) == 0 {
		return
	}
	jar := map[string]string{}
	for _, pair := range strings.Split(d.ScanJar, "; ") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		eq := strings.Index(pair, "=")
		if eq <= 0 {
			continue
		}
		jar[pair[:eq]] = pair[eq+1:]
	}
	for k, v := range cookies {
		jar[k] = v
	}
	parts := []string{}
	for k, v := range jar {
		parts = append(parts, k+"="+v)
	}
	d.ScanJar = strings.Join(parts, "; ")
	op.MustSaveDriverStorage(d)
}

// 解析 Set-Cookie 头 (提取 name=value, 忽略属性)
func parseSetCookie(values []string) map[string]string {
	out := map[string]string{}
	skip := map[string]bool{"max-age": true, "expires": true, "path": true, "domain": true, "secure": true, "httponly": true, "samesite": true}
	for _, line := range values {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		first := strings.SplitN(line, ";", 2)[0]
		eq := strings.Index(first, "=")
		if eq <= 0 {
			continue
		}
		name := strings.TrimSpace(first[:eq])
		value := strings.TrimSpace(first[eq+1:])
		if name == "" || value == "" || skip[strings.ToLower(name)] {
			continue
		}
		out[name] = value
	}
	return out
}

// 1. 获取扫码 token
func (d *QuarkOrUC) getScanToken(ctx context.Context) (string, string, error) {
	reqID := newReqID()
	url := "https://uop.quark.cn/cas/ajax/getTokenForQrcodeLogin?client_id=532&v=1.2&request_id=" + reqID
	body, err := d.scanGet(ctx, url)
	if err != nil {
		return "", "", err
	}
	var j struct {
		Status int `json:"status"`
		Data   struct {
			Members struct {
				Token string `json:"token"`
			} `json:"members"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return "", "", err
	}
	if j.Data.Members.Token == "" {
		return "", "", errors.New("获取扫码token失败: " + string(body))
	}
	return j.Data.Members.Token, reqID, nil
}

// 2. 构造二维码内容
func (d *QuarkOrUC) buildScanQRContent(token string) string {
	return scanLoginPage + "?token=" + token + "&client_id=532&ssb=weblogin" +
		"&uc_param_str=&uc_biz_str=" + "S:custom|OPT:SAREA@0|OPT:IMMERSIVE@1|OPT:BACK_BTN_STYLE@0"
}

// 3. 轮询扫码结果, 返回 service_ticket 或空串 (未扫码)
func (d *QuarkOrUC) pollScan(ctx context.Context, token, reqID string) (string, error) {
	url := "https://uop.quark.cn/cas/ajax/getServiceTicketByQrcodeToken?client_id=532&v=1.2&request_id=" + reqID + "&token=" + token
	body, err := d.scanGet(ctx, url)
	if err != nil {
		return "", err
	}
	var j struct {
		Status int `json:"status"`
		Data   struct {
			Members struct {
				ServiceTicket string `json:"service_ticket"`
			} `json:"members"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return "", err
	}
	if j.Status == 2000000 {
		return j.Data.Members.ServiceTicket, nil
	}
	return "", nil
}

// 4. 用 service_ticket 换取完整 cookie (含 __puus)
func (d *QuarkOrUC) loginByScan(ctx context.Context, serviceTicket string) (string, error) {
	steps := []string{
		"https://uop.quark.cn/",
		"https://pan.quark.cn/",
		"https://pan.quark.cn/account/info?st=" + serviceTicket + "&lw=scan",
		"https://pan.quark.cn/account/user_login_method_info?fr=pc&platform=pc",
		"https://drive-pc.quark.cn/1/clouddrive/auth/pc/flush?pr=ucpro&fr=pc&uc_param_str=",
	}
	for _, u := range steps {
		if _, err := d.scanGet(ctx, u); err != nil {
			return "", err
		}
	}
	if !strings.Contains(d.ScanJar, "__puus") {
		return "", errors.New("扫码登录后未获取到 __puus")
	}
	return d.ScanJar, nil
}

// 请求 id 生成 (uuid-like)
func newReqID() string {
	n := time.Now().UnixNano()
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uint32(n>>32), uint16(n>>16)&0xffff, uint16(n)&0xffff,
		uint16(n>>8)&0xffff, uint64(n)&0xffffffffffff)
}

// 生成二维码 base64 PNG (供 OpenList 前端渲染)
func (d *QuarkOrUC) qrPNGBase64(content string) (string, error) {
	png, err := qrcode.Encode(content, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}

// 开始扫码: 生成二维码, 返回 need verify 错误 (含 HTML 二维码页面)
func (d *QuarkOrUC) startScan(ctx context.Context) error {
	token, reqID, err := d.getScanToken(ctx)
	if err != nil {
		return err
	}
	d.ScanToken = token
	d.ScanReqID = reqID
	d.ScanTime = time.Now().Unix()
	op.MustSaveDriverStorage(d)

	qrContent := d.buildScanQRContent(token)
	qrImg, err := d.qrPNGBase64(qrContent)
	if err != nil {
		return err
	}
	qrPage := fmt.Sprintf(`<body>
        <img src="%s"/>
    </body>`, qrImg)
	return fmt.Errorf("need verify: \n%s", qrPage)
}
