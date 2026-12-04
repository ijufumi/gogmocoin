package rest

import (
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/common/consts"
	"github.com/stretchr/testify/assert"
)

func Test_needsPrice(t *testing.T) {
	assert.True(t, needsPrice(consts.ExecutionTypeLIMIT))
	assert.True(t, needsPrice(consts.ExecutionTypeSTOP))
	assert.False(t, needsPrice(consts.ExecutionTypeMARKET))
}
