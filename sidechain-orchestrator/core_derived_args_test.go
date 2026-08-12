package orchestrator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A Core binary given no arguments starts on mainnet in Core's own datadir,
// which is the wrong chain in the wrong place.
func TestCoreDerivedSidechainGetsItsOwnChainAndDatadir(t *testing.T) {
	o := &Orchestrator{Network: "regtest", configs: map[string]BinaryConfig{
		"enforcer": {Name: "enforcer", Port: 50051},
	}}
	opts := StartOpts{}
	o.injectCoreDerivedArgs(BinaryConfig{Name: "inquisition", Port: 18743, Slot: 119}, &opts)

	require.NotEmpty(t, opts.TargetArgs)
	assert.Contains(t, opts.TargetArgs, "-chain=regtest")
	assert.Contains(t, opts.TargetArgs, "-rpcport=18743")
	// Not the mainchain's 18445, which it would otherwise default to.
	assert.Contains(t, opts.TargetArgs, "-port=18744")
	assert.Contains(t, opts.TargetArgs, "-sidechainslot=119")
	assert.Contains(t, opts.TargetArgs, "-enforcerport=50051")
	// Settling a failed bundle reads the transaction that opened it.
	assert.Contains(t, opts.TargetArgs, "-txindex")

	// The CUSF sidechains take none of this.
	other := StartOpts{}
	o.injectCoreDerivedArgs(BinaryConfig{Name: "thunder", Port: 6000, Slot: 9}, &other)
	assert.Empty(t, other.TargetArgs)
}
