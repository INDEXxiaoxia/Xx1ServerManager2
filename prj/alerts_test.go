package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAlertCountingAndSuppression(t *testing.T) {
	m := alertEngine{states: map[string]alertStatus{}, recent: map[string]time.Time{}}
	rule := AlertRule{Name: "磁盘", Count: 2}
	now := time.Now()
	record := func(sid, msg string, err error, want bool) {
		t.Helper()
		_, send := m.record(rule, "rule/"+sid, sid, msg, err, 30, now)
		if send != want {
			t.Fatalf("%s %q: send=%t, want %t", sid, msg, send, want)
		}
	}
	record("a", "满", nil, false)
	record("b", "满", nil, false)
	record("a", "满", nil, true)
	record("b", "满", nil, true)
	record("a", "", nil, false)
	record("a", "满", nil, false)
	record("a", "满", nil, false)
	record("a", "", errors.New("断开"), true)
	record("a", "", errors.New("断开"), false)
	now = now.Add(31 * time.Minute)
	record("a", "满", nil, false)
	record("a", "满", nil, true)
}
func TestAlertChannelSurvivesMasterPasswordChanges(t *testing.T) {
	a := newTestApp(t)
	if err := a.ensureMachineKey(); err != nil {
		t.Fatal(err)
	}
	if err := a.initAlerts(); err != nil {
		t.Fatal(err)
	}
	c := AlertChannel{Name: "团队", Kind: "钉钉", Address: "https://oapi.dingtalk.com/robot/send?access_token=example-token", Secret: "example-secret"}
	if err := a.SaveAlertChannel(c); err != nil {
		t.Fatal(err)
	}
	stored, _ := a.store.GetSetting(channelKey)
	if stored == "" || strings.Contains(stored, "example") {
		t.Fatal("credential storage")
	}
	if err := a.SetMasterPassword("old"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ChangeMasterPassword("old", "new"); err != nil {
		t.Fatal(err)
	}
	got, err := a.loadChannels()
	if err != nil || len(got) != 1 || got[0].Secret != c.Secret || got[0].Address != c.Address {
		t.Fatal("channel migration failed", err)
	}
	data, err := a.AlertDashboard()
	if err != nil {
		t.Fatal(err)
	}
	entry := data["channels"].([]AlertChannel)[0]
	if entry.Address != "" || entry.Secret != "" {
		t.Fatal("dashboard exposed webhook credentials")
	}
}

func TestAlertWidgetSwitchPersistsOnlyVisibility(t *testing.T) {
	a := newTestApp(t)
	if err := a.ensureMachineKey(); err != nil {
		t.Fatal(err)
	}
	if err := a.initAlerts(); err != nil {
		t.Fatal(err)
	}
	original := a.alerts.options
	for _, visible := range []bool{true, false, true} {
		if err := a.SetAlertWidgetVisible(visible); err != nil {
			t.Fatal(err)
		}
		select {
		case <-a.alerts.widgetChanged:
		default:
			t.Fatal("widget loop not notified")
		}
		var saved AlertOptions
		if err := a.readAlert("monitor.options", &saved); err != nil {
			t.Fatal(err)
		}
		original.Widget = visible
		if saved != original || a.alerts.options != original {
			t.Fatalf("unexpected options after toggle: %#v", saved)
		}
	}
}

func TestAlertNoticeIncludesObservedValueAndServerIdentity(t *testing.T) {
	a := newTestApp(t)
	g := addTestGroup(t, a, "生产组")
	id := addTestServer(t, a, "web-01", g)
	sv, e := a.store.GetServerByID(id)
	if e != nil {
		t.Fatal(e)
	}
	r := AlertRule{Kind: "系统", Metric: "磁盘剩余", Threshold: 10, Mounts: []string{"/data"}, Count: 3, Name: "数据盘"}
	n := a.ruleNotice(r, sv, alertStatus{Message: "/data 剩余 8 GiB", Server: sv.Name, At: time.Now()}, false)
	ding := n.payload("钉钉")
	fei := n.payload("飞书")
	if ding["msgtype"] != "markdown" || fei["msg_type"] != "post" {
		t.Fatal("unexpected webhook type")
	}
	for _, message := range []string{n.mailBody(), ding["markdown"].(map[string]string)["text"], fmt.Sprint(fei["content"])} {
		for _, want := range []string{"数据盘", "生产组", "web-01", sv.Host, "/data 剩余 8 GiB", "10 GiB", "连续 3 次", "检测时间"} {
			if !strings.Contains(message, want) {
				t.Errorf("missing %q in %s", want, message)
			}
		}
	}
}

func TestWidgetSizeChangesWhileHidden(t *testing.T) {
	a := newTestApp(t)
	if err := a.ensureMachineKey(); err != nil {
		t.Fatal(err)
	}
	if err := a.initAlerts(); err != nil {
		t.Fatal(err)
	}
	if a.alerts.options.Widget {
		t.Fatal("new widget should start hidden")
	}
	if err := a.SetAlertWidgetAppearance("xl", false, "", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case <-a.alerts.widgetChanged:
	default:
		t.Fatal("size change did not wake widget loop")
	}
	if err := a.initAlerts(); err != nil {
		t.Fatal(err)
	}
	if got := a.alerts.options; got.Widget || got.WidgetSize != "xl" || got.Interval != 5 {
		t.Fatalf("unexpected restored configuration: %#v", got)
	}
}
