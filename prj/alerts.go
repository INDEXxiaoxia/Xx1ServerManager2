package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"ServerManager2/internal/models"
	"ServerManager2/internal/sshx"
	"github.com/google/uuid"
)

type AlertRule struct {
	ID, Name, Kind, Metric, Target string
	Servers, Mounts, Channels      []string
	Threshold                      float64
	Count                          int
	Enabled                        bool
}
type AlertChannel struct{ ID, Name, Kind, Address, User, Secret, Recipient string }
type AlertOptions struct {
	WidgetSize              string
	Interval, Quiet         int
	Retry, Widget, Custom   bool
	NormalImage, AlarmImage string
}
type AlertLog struct{ Time, Rule, Kind, Server, Message, Channel, Status string }
type alertStatus struct {
	Count           int
	Rule            string
	Message, Server string
	At              time.Time
}
type alertEngine struct {
	sync.Mutex
	options       AlertOptions
	rules         []AlertRule
	logs          []AlertLog
	widgetChanged chan struct{}
	slots         chan struct{}
	recent        map[string]time.Time
	states        map[string]alertStatus
	versions      map[string]int
	busy          map[string]bool
	due           time.Time
	theme         string
}

const channelKey = "monitor.channels.encrypted"

func (a *App) readAlert(key string, v any) error {
	s, e := a.store.GetSetting(key)
	if e != nil || s == "" {
		return e
	}
	return json.Unmarshal([]byte(s), v)
}
func (a *App) writeAlert(key string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return a.store.SetSetting(key, string(b))
}
func (a *App) loadChannels() ([]AlertChannel, error) {
	s, e := a.store.GetSetting(channelKey)
	if e != nil || s == "" {
		return []AlertChannel{}, e
	}
	s, e = a.crypto.DecryptPassword(s)
	if e != nil {
		return nil, e
	}
	var c []AlertChannel
	e = json.Unmarshal([]byte(s), &c)
	return c, e
}
func (a *App) saveChannels(c []AlertChannel) error {
	b, e := json.Marshal(c)
	if e != nil {
		return e
	}
	s, e := a.crypto.EncryptPassword(string(b))
	if e != nil {
		return e
	}
	return a.store.SetSetting(channelKey, s)
}
func (a *App) requireAlertAccess() error {
	if a.crypto == nil || !a.IsUnlocked() {
		return errors.New("请先解锁应用")
	}
	return nil
}
func (a *App) initAlerts() error {
	m := &a.alerts
	m.options = AlertOptions{Widget: false, WidgetSize: "large", Interval: 5, Quiet: 30}
	settings, err := a.store.GetSettings()
	if err != nil {
		return err
	}
	m.widgetChanged = make(chan struct{}, 1)
	m.slots = make(chan struct{}, max(1, min(settings.MaxConcurrent, 32)))
	m.recent = map[string]time.Time{}
	if e := a.readAlert("monitor.lastSent", &m.recent); e != nil {
		return e
	}
	m.states = map[string]alertStatus{}
	m.versions = map[string]int{}
	m.busy = map[string]bool{}
	if e := a.readAlert("monitor.options", &m.options); e != nil {
		return e
	}
	if e := a.readAlert("monitor.rules", &m.rules); e != nil {
		return e
	}
	return a.readAlert("monitor.logs", &m.logs)
}
func (a *App) AlertDashboard() (map[string]any, error) {
	if e := a.requireAlertAccess(); e != nil {
		return nil, e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	cs, e := a.loadChannels()
	if e != nil {
		return nil, e
	}
	for i := range cs {
		cs[i].Secret = ""
		if cs[i].Kind != "邮箱" {
			cs[i].Address = ""
		}
	}
	conditions := make(map[string]string, len(m.rules))
	for _, r := range m.rules {
		conditions[r.ID] = r.condition()
	}
	return map[string]any{"conditions": conditions, "rules": slices.Clone(m.rules), "channels": cs, "options": m.options, "logs": slices.Clone(m.logs)}, nil
}

// SetAlertWidgetVisible applies just the visibility switch; other form fields remain drafts.
func (a *App) SetAlertWidgetVisible(visible bool) error {
	return a.updateWidgetOptions(func(next *AlertOptions) { next.Widget = visible })
}
func (a *App) SetAlertWidgetAppearance(size string, custom bool, normal, alarm string) error {
	if e := validateWidgetAppearance(size, normal, alarm); e != nil {
		return e
	}
	return a.updateWidgetOptions(func(next *AlertOptions) {
		next.WidgetSize = size
		next.Custom = custom
		next.NormalImage = normal
		next.AlarmImage = alarm
	})
}
func (a *App) updateWidgetOptions(update func(*AlertOptions)) error {
	if err := a.requireAlertAccess(); err != nil {
		return err
	}
	m := &a.alerts
	m.Lock()
	next := m.options
	update(&next)
	err := a.writeAlert("monitor.options", next)
	if err == nil {
		m.options = next
	}
	m.Unlock()
	if err == nil {
		select {
		case m.widgetChanged <- struct{}{}:
		default:
		}
	}
	return err
}
func validateWidgetAppearance(size, normal, alarm string) error {
	if !slices.Contains([]string{"medium", "large", "xl"}, size) {
		return errors.New("无效的悬浮窗尺寸")
	}
	for _, s := range []string{normal, alarm} {
		if s != "" && (!strings.HasPrefix(s, "data:image/png;base64,") || len(s) > 512000) {
			return errors.New("图片格式或大小不适合悬浮窗")
		}
	}
	return nil
}
func (a *App) SaveAlertOptions(o AlertOptions) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	if o.WidgetSize == "" {
		o.WidgetSize = "large"
	}
	if o.Interval < 1 || o.Interval > 10080 || o.Quiet < 0 || o.Quiet > 10080 {
		return errors.New("分钟数超出范围")
	}
	if err := validateWidgetAppearance(o.WidgetSize, o.NormalImage, o.AlarmImage); err != nil {
		return err
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	if e := a.writeAlert("monitor.options", o); e != nil {
		return e
	}
	if m.options.Interval != o.Interval {
		m.due = time.Time{}
	}
	m.options = o
	return nil
}
func (a *App) SaveAlertChannel(c AlertChannel) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	cs, e := a.loadChannels()
	if e != nil {
		return e
	}
	i := slices.IndexFunc(cs, func(v AlertChannel) bool { return v.ID == c.ID })
	if i >= 0 && cs[i].Kind == c.Kind {
		if c.Secret == "" {
			c.Secret = cs[i].Secret
		}
		if c.Address == "" {
			c.Address = cs[i].Address
		}
	}
	if e = validateChannel(c); e != nil {
		return e
	}
	if i < 0 {
		c.ID = uuid.NewString()
		cs = append(cs, c)
	} else {
		cs[i] = c
	}
	return a.saveChannels(cs)
}
func (a *App) DeleteAlertChannel(id string) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	for _, r := range m.rules {
		if slices.Contains(r.Channels, id) {
			return errors.New("请先从报警规则中移除此推送方式")
		}
	}
	cs, e := a.loadChannels()
	if e != nil {
		return e
	}
	return a.saveChannels(slices.DeleteFunc(cs, func(c AlertChannel) bool { return c.ID == id }))
}
func (a *App) TestAlertChannel(id string) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	cs, e := a.loadChannels()
	m.Unlock()
	if e != nil {
		return e
	}
	for _, c := range cs {
		if c.ID == id {
			return sendAlert(c, alertNotice{Title: "Xx1ServerManager2 · 推送测试", Fields: [][2]string{{"推送方式", c.Name}, {"说明", "这是一条测试消息，用于确认告警可以送达。"}, {"发送时间", time.Now().Format(time.DateTime)}}})
		}
	}
	return errors.New("推送方式不存在")
}
func (m *alertEngine) forget(id string) {
	m.versions[id]++
	for k := range m.states {
		if strings.HasPrefix(k, id+"/") {
			delete(m.states, k)
		}
	}
}
func (a *App) SaveAlertRule(r AlertRule) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	if strings.TrimSpace(r.Name) == "" || len(r.Servers) == 0 || len(r.Channels) == 0 || r.Count < 1 || r.Count > 1000 {
		return errors.New("请填写规则名，并选择服务器、推送方式及有效连续次数")
	}
	switch r.Kind {
	case "系统":
		if !slices.Contains([]string{"CPU", "内存", "磁盘占用", "磁盘剩余"}, r.Metric) || math.IsNaN(r.Threshold) || r.Threshold < 0 || (r.Metric != "磁盘剩余" && r.Threshold > 100) {
			return errors.New("系统阈值无效")
		}
		if strings.HasPrefix(r.Metric, "磁盘") && len(r.Mounts) == 0 {
			return errors.New("请选择挂载点")
		}
	case "接口":
		u, e := url.ParseRequestURI(r.Target)
		if e != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			return errors.New("请输入 HTTP(S) 接口地址")
		}
	case "进程", "容器":
		if r.Target == "" || r.Kind == "进程" && len(r.Servers) != 1 {
			return errors.New("请选择监测对象，进程仅支持单台服务器")
		}
	default:
		return errors.New("未知规则类型")
	}
	for _, sid := range r.Servers {
		if sv, e := a.store.GetServerByID(sid); e != nil || sv == nil {
			return errors.New("服务器不存在")
		}
	}
	cs, e := a.loadChannels()
	if e != nil {
		return e
	}
	for _, id := range r.Channels {
		if !slices.ContainsFunc(cs, func(c AlertChannel) bool { return c.ID == id }) {
			return errors.New("推送方式已删除")
		}
	}
	rules := slices.Clone(m.rules)
	i := slices.IndexFunc(rules, func(v AlertRule) bool { return v.ID == r.ID })
	if i < 0 {
		r.ID = uuid.NewString()
		rules = append(rules, r)
	} else {
		rules[i] = r
	}
	if e = a.writeAlert("monitor.rules", rules); e != nil {
		return e
	}
	m.rules = rules
	m.forget(r.ID)
	return nil
}
func (a *App) DeleteAlertRule(id string) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	rules := slices.DeleteFunc(slices.Clone(m.rules), func(r AlertRule) bool { return r.ID == id })
	if e := a.writeAlert("monitor.rules", rules); e != nil {
		return e
	}
	m.rules = rules
	m.forget(id)
	return nil
}
func (a *App) ClearAlertLogs() error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	defer m.Unlock()
	if e := a.writeAlert("monitor.logs", []AlertLog{}); e != nil {
		return e
	}
	m.logs = nil
	return nil
}
func (a *App) AlertTargets(sid, kind string) ([]string, error) {
	if e := a.requireAlertAccess(); e != nil {
		return nil, e
	}
	if kind == "磁盘" {
		v, e := a.fetchStats(sid)
		if e != nil {
			return nil, e
		}
		var mounts []string
		for _, d := range v["disks"].([]models.DiskInfo) {
			mounts = append(mounts, d.Mount)
		}
		return mounts, nil
	}
	cmd := "ps -eo comm="
	if kind == "容器" {
		cmd = "docker ps -a --format '{{.Names}}'"
	} else if kind != "进程" {
		return nil, errors.New("未知对象类型")
	}
	out, e := a.RunRemoteCommand(sid, cmd, 15)
	if e != nil {
		return nil, e
	}
	names := strings.Split(out, "\n")
	sort.Strings(names)
	return slices.DeleteFunc(slices.Compact(names), func(s string) bool { return s == "" }), nil
}
func (a *App) alertProbe(r AlertRule, sid string) (string, error) {
	sv, err := a.getServerWithPassword(sid)
	if err != nil {
		return "", err
	}
	c := a.newServerClient(sv, 10)
	c.RequestRoot = nil
	if err = c.Connect(); err != nil {
		return "", err
	}
	defer c.Close()
	return probeConnected(c, r)
}
func probeConnected(c *sshx.Client, r AlertRule) (string, error) {
	run := func(cmd string, seconds int) (string, error) {
		code, out, msg := c.ExecCommandLimited(cmd, seconds, false)
		if code != 0 {
			if msg == "" {
				msg = fmt.Sprintf("远程命令退出码 %d", code)
			}
			return "", errors.New(strings.TrimSpace(msg))
		}
		return strings.TrimSpace(out), nil
	}
	switch r.Kind {
	case "系统":
		v := c.GetSystemStats()
		var messages []string
		switch r.Metric {
		case "CPU", "内存":
			key := "cpuUsage"
			if r.Metric == "内存" {
				key = "memUsage"
				if toI64(v["memTotal"]) <= 0 {
					return "", errors.New("内存采集失败")
				}
			} else if v["cpuSampleOK"] != true {
				return "", errors.New("CPU 采集失败")
			}
			pct := toF64(v[key])
			if pct > r.Threshold {
				return fmt.Sprintf("%s 占用 %.1f%%", r.Metric, pct), nil
			}
		default:
			for _, mount := range r.Mounts {
				found := false
				for _, d := range v["disks"].([]models.DiskInfo) {
					if d.Mount != mount {
						continue
					}
					found = true
					free := float64(d.AvailMB) / 1024
					if r.Metric == "磁盘剩余" && free < r.Threshold {
						messages = append(messages, fmt.Sprintf("%s 剩余 %.1f GiB", mount, free))
					}
					if r.Metric == "磁盘占用" && d.Usage > r.Threshold {
						messages = append(messages, fmt.Sprintf("%s 已用 %.1f%%", mount, d.Usage))
					}
				}
				if !found {
					return "", fmt.Errorf("未找到挂载点 %s", mount)
				}
			}
		}
		return strings.Join(messages, " · "), nil
	case "接口":
		quoted := "'" + strings.ReplaceAll(r.Target, "'", "'\\''") + "'"
		out, e := run("command -v curl >/dev/null || exit 127; curl -fsS --max-time 12 -o /dev/null -- "+quoted+" 2>/dev/null && echo OK || echo DOWN", 18)
		if e != nil {
			return "", e
		}
		if out != "OK" {
			return "接口无法访问 · " + r.Target, nil
		}
	case "容器", "进程":
		cmd := "ps -eo comm="
		if r.Kind == "容器" {
			cmd = "docker ps --format '{{.Names}}'"
		}
		out, e := run(cmd, 15)
		if e != nil {
			return "", e
		}
		if !slices.Contains(strings.Split(out, "\n"), r.Target) {
			return r.Kind + "已停止 · " + r.Target, nil
		}
	}
	return "", nil
}
func (a *App) alertLoop() {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	defer a.closeAlertWidget()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-a.alerts.widgetChanged:
			if a.IsUnlocked() {
				a.syncAlertWidget()
			} else {
				a.closeAlertWidget()
			}
		case now := <-tick.C:
			if !a.IsUnlocked() {
				a.closeAlertWidget()
				continue
			}
			m := &a.alerts
			m.Lock()
			var ids []string
			if !now.Before(m.due) {
				for _, r := range m.rules {
					if r.Enabled {
						ids = append(ids, r.ID)
					}
				}
				m.due = now.Add(time.Duration(m.options.Interval) * time.Minute)
			}
			m.Unlock()
			for _, id := range ids {
				go a.runAlertRule(id, false)
			}
			a.syncAlertWidget()
		}
	}
}
func (a *App) RunAlertRule(id string) error { return a.runAlertRule(id, true) }
func (a *App) runAlertRule(id string, manual bool) error {
	if e := a.requireAlertAccess(); e != nil {
		return e
	}
	m := &a.alerts
	m.Lock()
	i := slices.IndexFunc(m.rules, func(r AlertRule) bool { return r.ID == id })
	if i < 0 || m.busy[id] {
		m.Unlock()
		return errors.New("规则不存在或正在执行")
	}
	if !manual && !m.rules[i].Enabled {
		m.Unlock()
		return nil
	}
	r, o, version := m.rules[i], m.options, m.versions[id]
	cs, e := a.loadChannels()
	if e != nil {
		m.Unlock()
		return e
	}
	m.busy[id] = true
	m.Unlock()
	defer func() { m.Lock(); delete(m.busy, id); m.Unlock() }()
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	case <-a.ctx.Done():
		return a.ctx.Err()
	}
	for _, sid := range r.Servers {
		m.Lock()
		valid := m.versions[id] == version
		m.Unlock()
		if !valid {
			return nil
		}
		if !a.IsUnlocked() {
			return errors.New("应用已锁定")
		}
		msg, err := a.alertProbe(r, sid)
		if o.Retry {
			for n := 0; n < 3 && err != nil && a.IsUnlocked(); n++ {
				msg, err = a.alertProbe(r, sid)
			}
		}
		server := sid
		sv, _ := a.store.GetServerByID(sid)
		if sv != nil {
			server = sv.Name
		}
		key := id + "/" + sid
		m.Lock()
		if m.versions[id] != version || !a.IsUnlocked() {
			m.Unlock()
			return nil
		}
		state, send := m.record(r, key, server, msg, err, o.Quiet, time.Now())
		if send {
			if e := a.writeAlert("monitor.lastSent", m.recent); e != nil {
				m.Unlock()
				return e
			}
		}
		m.Unlock()
		if !send {
			continue
		}
		msg = state.Message
		notice := a.ruleNotice(r, sv, state, err != nil)
		for _, c := range cs {
			if !slices.Contains(r.Channels, c.ID) {
				continue
			}
			if !a.IsUnlocked() {
				return nil
			}
			status := "已发送"
			if e := sendAlert(c, notice); e != nil {
				status = "发送失败 · " + e.Error()
			}
			m.Lock()
			m.logs = append([]AlertLog{{time.Now().Format("2006-01-02 15:04:05"), r.Name, r.Kind, server, msg, c.Name, status}}, m.logs...)
			if len(m.logs) > 100 {
				m.logs = m.logs[:100]
			}
			e := a.writeAlert("monitor.logs", m.logs)
			m.Unlock()
			if e != nil {
				return e
			}
		}
	}
	return nil
}

// record tracks consecutive observations per rule and server. Delivery failures
// and resource alerts have separate cooldowns, even after a healthy sample.
func (m *alertEngine) record(r AlertRule, key, server, msg string, err error, quiet int, now time.Time) (alertStatus, bool) {
	state := m.states[key]
	if msg == "" && err == nil {
		delete(m.states, key)
		return alertStatus{}, false
	}
	deliveryKey := key
	if err != nil {
		state.Count = 0
		msg = "检测执行失败 · " + err.Error()
		deliveryKey += "/error"
	} else {
		state.Count++
		if state.Count < r.Count {
			state.Message = ""
			m.states[key] = state
			return state, false
		}
	}
	state.Message = msg
	state.Rule = r.Name
	state.Server = server
	state.At = now
	m.states[key] = state
	if now.Sub(m.recent[deliveryKey]) < time.Duration(quiet)*time.Minute {
		return state, false
	}
	// Seven days is the longest configurable suppression interval.
	for id, last := range m.recent {
		if now.Sub(last) > 7*24*time.Hour {
			delete(m.recent, id)
		}
	}
	m.recent[deliveryKey] = now
	return state, true
}
