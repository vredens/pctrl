package process

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessIdentifier(t *testing.T) {
	var id Identifier
	var err error

	id, err = ParseProcessIdentifier("the-process:1234")
	if !assert.Nil(t, err) {
		t.FailNow()
	}
	assert.Nil(t, id.Validate())
	assert.Equal(t, "the-process", id.proc)
	assert.Equal(t, "1234", id.pid)

	_, err = ParseProcessIdentifier("the process:1234")
	assert.Error(t, err)
}
