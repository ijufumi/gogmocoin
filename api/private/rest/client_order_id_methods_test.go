package rest

import (
	"context"
	"strings"
	"testing"

	"github.com/ijufumi/gogmocoin/v2/api/private/rest/model"
	"github.com/stretchr/testify/assert"
)

// These tests only cover input validation, which fails before any request is sent.

func Test_ClientOrderIDValidation(t *testing.T) {
	ctx := context.Background()
	c := NewWithKeys("key", "secret")
	invalid := "0f8fad5b-d9cb-469f-a165-70867728950e"

	_, err := c.OrderWithRequestWithContext(ctx, model.OrderReq{ClientOrderID: invalid})
	assert.ErrorContains(t, err, "clientOrderId")

	_, err = c.CloseOrderWithRequestWithContext(ctx, model.CloseOrderReq{ClientOrderID: invalid})
	assert.ErrorContains(t, err, "clientOrderId")

	_, err = c.CloseBulkOrderWithRequestWithContext(ctx, model.CloseBulkOrderReq{ClientOrderID: invalid})
	assert.ErrorContains(t, err, "clientOrderId")

	_, err = c.ExecutionsByClientOrderIDWithContext(ctx, invalid)
	assert.ErrorContains(t, err, "clientOrderId")

	_, err = c.OrdersByClientOrderIDsWithContext(ctx, "abc", invalid)
	assert.ErrorContains(t, err, "clientOrderId")
}

func Test_OrdersByClientOrderIDs_Count(t *testing.T) {
	ctx := context.Background()
	c := NewWithKeys("key", "secret")

	_, err := c.OrdersByClientOrderIDsWithContext(ctx)
	assert.ErrorContains(t, err, "got 0")

	ids := strings.Split(strings.Repeat("a,", 11)[:21], ",")
	_, err = c.OrdersByClientOrderIDsWithContext(ctx, ids...)
	assert.ErrorContains(t, err, "got 11")
}
