package version

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsRelease(t *testing.T) {
	assert.True(t, isRelease("3.2.0"))
	assert.True(t, isRelease("v3.2.0-next"))
	assert.False(t, isRelease("1234567"))
	assert.False(t, isRelease("a1b2c3d-dirty"))
	assert.False(t, isRelease(""))
}

func TestOrgSuffixComparesAsUpstreamRelease(t *testing.T) {
	previous := Current
	t.Cleanup(func() {
		Current = previous
	})

	Current = "3.5.0-PNL"
	assert.Equal(t, "3.5.0", Upstream())
	assert.False(t, isOlder("3.5.0"))
	assert.False(t, isOlder("3.4.0"))
	assert.True(t, isOlder("3.6.0"))

	// Moving a database back to an image of main keeps working
	Current = "3.5.0"
	assert.False(t, isOlder("3.5.0-PNL"))
}
