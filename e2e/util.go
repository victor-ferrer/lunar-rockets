package e2e

import (
	"encoding/json"
	"lunar_rockets/internal/api/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertResponse(t *testing.T, aggregate model.RocketAggregate, opts []RocketAggregateOption) {
	expected := model.RocketAggregate{}
	for _, opt := range opts {
		expected = opt(expected)
	}

	expectedStr, err := json.Marshal(expected)
	assert.NoError(t, err)
	actualStr, err := json.Marshal(aggregate)
	assert.NoError(t, err)

	assert.JSONEq(t, string(expectedStr), string(actualStr))

}
