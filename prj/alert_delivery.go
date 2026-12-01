package main

import (
	"ServerManager2/internal/models"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func validateChannel(c AlertChannel) error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("请填写推送名称")
	}
	if c.Kind == "邮箱" {
		host, port, e := net.SplitHostPort(c.Address)
		if e != nil || host == "" || port == "" {
			return errors.New("请填写 SMTP 主机:端口")
		}
		for _, v := range []string{c.User, c.Recipient} {
			a, e := mail.ParseAddress(v)
			if e != nil || a.Address != v {
				return errors.New("请填写有效的邮箱地址")
			}
		}
		return nil
	}
	u, e := url.Parse(c.Address)
	if e != nil || u.Scheme != "https" || u.User != nil {
		return errors.New("机器人 Webhook 地址无效")
	}
	switch c.Kind {
	case "钉钉":
		if u.Host != "oapi.dingtalk.com" {
			return errors.New("请使用钉钉机器人地址")
		}
	case "飞书":
		if u.Host != "open.feishu.cn" && u.Host != "open.larksuite.com" {
			return errors.New("请使用飞书机器人地址")
		}
	default:
		return errors.New("无效的推送类型")
	}
	return nil
}

type alertNotice struct {
	Title  string
	Fields [][2]string
}

func (r AlertRule) condition() string {
	var condition string
	switch r.Kind {
	case "系统":
		unit, op := "%", "超过"
		if r.Metric == "磁盘剩余" {
			unit, op = " GiB", "低于"
		}
		condition = fmt.Sprintf("%s%s %g%s", r.Metric, op, r.Threshold, unit)
		if strings.HasPrefix(r.Metric, "磁盘") {
			condition += "（" + strings.Join(r.Mounts, "、") + "）"
		}
	case "接口":
		condition = r.Target + " 无法访问"
	default:
		condition = r.Target + " 停止运行"
	}
	return fmt.Sprintf("%s · 连续 %d 次", condition, r.Count)
}
func (a *App) ruleNotice(r AlertRule, sv *models.Server, state alertStatus, failed bool) alertNotice {
	title := "监测告警"
	if failed {
		title = "监测执行失败"
	}
	address, group := "地址未知", "未分组"
	if sv != nil {
		address = net.JoinHostPort(sv.Host, strconv.Itoa(sv.Port))
		if len(sv.GroupIDs) > 0 {
			group = "分组未知"
			groups, _ := a.store.GetGroups()
			for _, g := range groups {
				if g.ID == sv.GroupIDs[0] {
					group = g.Name
					break
				}
			}
		}
	}
	return alertNotice{Title: title + " · " + r.Name, Fields: [][2]string{{"触发原因", state.Message}, {"服务器名称", state.Server}, {"服务器地址", address}, {"服务器分组", group}, {"规则类型", r.Kind}, {"配置条件", r.condition()}, {"检测时间", state.At.Format("2006-01-02 15:04:05 -07:00")}}}
}
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
func markdownLiteral(s string) string {
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "`", "\\`").Replace(html.EscapeString(oneLine(s)))
}
func (n alertNotice) payload(kind string) map[string]any {
	title := oneLine(n.Title)
	if kind == "钉钉" {
		lines := []string{"### " + markdownLiteral(title)}
		for _, f := range n.Fields {
			lines = append(lines, "**"+f[0]+"**　"+markdownLiteral(f[1]))
		}
		return map[string]any{"msgtype": "markdown", "markdown": map[string]string{"title": title, "text": strings.Join(lines, "\n\n")}}
	}
	rows := make([][]map[string]string, 0, len(n.Fields))
	for _, f := range n.Fields {
		rows = append(rows, []map[string]string{{"tag": "text", "text": f[0] + "　" + oneLine(f[1])}})
	}
	return map[string]any{"msg_type": "post", "content": map[string]any{"post": map[string]any{"zh_cn": map[string]any{"title": title, "content": rows}}}}
}
func (n alertNotice) mailBody() string {
	lines := []string{oneLine(n.Title), ""}
	for _, f := range n.Fields {
		lines = append(lines, f[0]+"　"+oneLine(f[1]))
	}
	return strings.Join(lines, "\r\n")
}
func sendAlert(c AlertChannel, msg alertNotice) error {
	if e := validateChannel(c); e != nil {
		return e
	}
	if c.Kind == "邮箱" {
		return sendAlertMail(c, msg)
	}
	address, _ := url.Parse(c.Address)
	payload := msg.payload(c.Kind)
	if c.Kind == "钉钉" {
		if c.Secret != "" {
			ts := fmt.Sprint(time.Now().UnixMilli())
			mac := hmac.New(sha256.New, []byte(c.Secret))
			mac.Write([]byte(ts + "\n" + c.Secret))
			q := address.Query()
			q.Set("timestamp", ts)
			q.Set("sign", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
			address.RawQuery = q.Encode()
		}
	} else {
		if c.Secret != "" {
			ts := fmt.Sprint(time.Now().Unix())
			mac := hmac.New(sha256.New, []byte(ts+"\n"+c.Secret))
			payload["timestamp"] = ts
			payload["sign"] = base64.StdEncoding.EncodeToString(mac.Sum(nil))
		}
	}
	body, e := json.Marshal(payload)
	if e != nil {
		return e
	}
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Post(address.String(), "application/json", bytes.NewReader(body))
	if e != nil {
		return errors.New("连接机器人服务失败，请检查网络")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("机器人 HTTP %d", resp.StatusCode)
	}
	var reply struct {
		ErrCode *int `json:"errcode"`
		Code    *int `json:"code"`
		Status  *int `json:"StatusCode"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&reply); e != nil {
		return errors.New("机器人返回无法识别的响应")
	}
	code := reply.Code
	if c.Kind == "钉钉" {
		code = reply.ErrCode
	} else if code == nil {
		code = reply.Status
	}
	if code == nil {
		return errors.New("机器人响应缺少状态码")
	}
	if *code != 0 {
		return fmt.Errorf("机器人拒绝推送，错误码 %d", *code)
	}
	return nil
}
func sendAlertMail(c AlertChannel, msg alertNotice) error {
	host, port, _ := net.SplitHostPort(c.Address)
	cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	dial := net.Dialer{Timeout: 10 * time.Second}
	var conn net.Conn
	var e error
	if port == "465" {
		conn, e = tls.DialWithDialer(&dial, "tcp", c.Address, cfg)
	} else {
		conn, e = dial.Dial("tcp", c.Address)
	}
	if e != nil {
		return e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	client, e := smtp.NewClient(conn, host)
	if e != nil {
		return e
	}
	defer client.Close()
	if port != "465" {
		if e = client.StartTLS(cfg); e != nil {
			return e
		}
	}
	if c.Secret != "" {
		if e = client.Auth(smtp.PlainAuth("", c.User, c.Secret, host)); e != nil {
			return e
		}
	}
	if e = client.Mail(c.User); e != nil {
		return e
	}
	if e = client.Rcpt(c.Recipient); e != nil {
		return e
	}
	w, e := client.Data()
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", c.User, c.Recipient, mime.QEncoding.Encode("UTF-8", oneLine(msg.Title)), msg.mailBody())
	if e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	return client.Quit()
}
