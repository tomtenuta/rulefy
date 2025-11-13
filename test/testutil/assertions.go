package testutil

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AssertJSONEqual compares two JSON byte slices for structural equality.
// This is useful when you don't care about formatting differences like
// whitespace or field order, only the actual JSON content.
func AssertJSONEqual(t *testing.T, expected, actual []byte) {
	t.Helper()

	var expectedObj, actualObj interface{}

	require.NoError(t, json.Unmarshal(expected, &expectedObj),
		"expected JSON is invalid")
	require.NoError(t, json.Unmarshal(actual, &actualObj),
		"actual JSON is invalid")

	assert.Equal(t, expectedObj, actualObj,
		"JSON structures do not match")
}

// AssertValidJSON checks if the given bytes represent valid JSON.
// Fails the test if the JSON is invalid.
func AssertValidJSON(t *testing.T, data []byte) {
	t.Helper()

	var obj interface{}
	require.NoError(t, json.Unmarshal(data, &obj),
		"data is not valid JSON")
}

// AssertJSONContains checks if the actual JSON contains the expected fields and values.
// This is useful for partial JSON matching where you only care about specific fields.
func AssertJSONContains(t *testing.T, expected map[string]interface{}, actual []byte) {
	t.Helper()

	var actualMap map[string]interface{}
	require.NoError(t, json.Unmarshal(actual, &actualMap),
		"actual JSON is invalid")

	for key, expectedValue := range expected {
		assert.Equal(t, expectedValue, actualMap[key],
			"JSON field %q does not match", key)
	}
}

// MarshalJSON is a helper to marshal structs to JSON for testing.
// Fails the test if marshaling fails.
func MarshalJSON(t *testing.T, v interface{}) []byte {
	t.Helper()

	data, err := json.Marshal(v)
	require.NoError(t, err, "failed to marshal to JSON")

	return data
}

// UnmarshalJSON is a helper to unmarshal JSON into a struct for testing.
// Fails the test if unmarshaling fails.
func UnmarshalJSON(t *testing.T, data []byte, v interface{}) {
	t.Helper()

	err := json.Unmarshal(data, v)
	require.NoError(t, err, "failed to unmarshal JSON")
}

// MarshalJSONIndent marshals structs to pretty-printed JSON for testing.
// Useful for debugging test failures with complex JSON structures.
func MarshalJSONIndent(t *testing.T, v interface{}) []byte {
	t.Helper()

	data, err := json.MarshalIndent(v, "", "  ")
	require.NoError(t, err, "failed to marshal to JSON")

	return data
}
