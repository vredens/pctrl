//go:build integration
// +build integration

package redis

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vredens/pctrl/process"
)

func TestRedisController(t *testing.T) {
	os.Setenv(evRedisAddr, "127.0.0.1:6379")
	ctrl, err := NewController(Config{KeyPrefix: "pctrl:tst"})
	assert.Nil(t, err)

	// cleanup and test the cleanup
	svcs, err := ctrl.List("")
	for _, svc := range svcs {
		assert.Nil(t, ctrl.Remove(svc.Name))
		t.Logf("removed old test service: %s", svc.Name)
	}

	ok, err := ctrl.Initialize("sys-comp-procname", process.CommandStop)
	assert.Nil(t, err)
	assert.True(t, ok)

	ok, err = ctrl.Initialize("sys-comp-procname", process.CommandStop)
	assert.Nil(t, err)
	assert.False(t, ok)

	assert.Nil(t, ctrl.SendCommand("sys-comp-procname", process.CommandStart))

	cmd, err := ctrl.Status("sys-comp-procname")
	assert.Nil(t, err)
	assert.Equal(t, process.CommandStart, cmd)

	for i := 0; i < 10; i++ {
		assert.Nil(t, ctrl.SendCommand(fmt.Sprintf("sys-comp-p%d", i), process.CommandStart))
	}
}
