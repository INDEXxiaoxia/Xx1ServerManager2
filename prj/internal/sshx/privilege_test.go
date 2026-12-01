package sshx

import (
	"strings"
	"testing"
)

func TestExplicitOperationRoot(t *testing.T) {
	c := New("host", 22, "user", "saved", 10)
	if cmd, _ := c.commandForOperation("id", false); strings.Contains(cmd, "sudo") {
		t.Fatal("ordinary command elevated")
	}
	if cmd, _ := c.commandForOperation("id", true); !strings.Contains(cmd, "sudo -S") {
		t.Fatal("explicit sudo ignored")
	}
	c.Username = "root"
	if cmd, _ := c.commandForOperation("id", true); cmd != "id" {
		t.Fatal("root wrapped")
	}
}
