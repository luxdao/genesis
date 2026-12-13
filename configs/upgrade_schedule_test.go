package configs

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// recordedNetworks keep the C-Chain genesis they were born with.
var recordedNetworks = []string{"mainnet", "testnet"}

type upgradeSchedule struct {
	PrecompileUpgrades []map[string]struct {
		BlockTimestamp *uint64 `json:"blockTimestamp"`
	} `json:"precompileUpgrades"`
}

func upgradeTimes(t *testing.T, network string) ([]string, []uint64) {
	t.Helper()
	var u upgradeSchedule
	readEmbedded(t, network, "upgrade.json", &u)
	var keys []string
	var times []uint64
	for i, entry := range u.PrecompileUpgrades {
		if len(entry) != 1 {
			t.Fatalf("%s: precompileUpgrades[%d] names %d precompiles, want 1", network, i, len(entry))
		}
		for k, v := range entry {
			if v.BlockTimestamp == nil {
				t.Fatalf("%s: %s has no blockTimestamp", network, k)
			}
			keys = append(keys, k)
			times = append(times, *v.BlockTimestamp)
		}
	}
	return keys, times
}

// The EVM refuses a chain config whose precompile upgrades run backwards in
// time (params/extras: "config block timestamp < previous timestamp").
func TestUpgradeScheduleIsOrdered(t *testing.T) {
	for _, network := range append(append([]string{}, recordedNetworks...), assembledNetworks...) {
		t.Run(network, func(t *testing.T) {
			keys, times := upgradeTimes(t, network)
			for i := 1; i < len(times); i++ {
				if times[i] < times[i-1] {
					t.Errorf("%s at [%d] activates at %d, before [%d] at %d", keys[i], i, times[i], i-1, times[i-1])
				}
			}
		})
	}
}

// A precompile whose activation is at or before the C-Chain genesis timestamp
// is configured into the genesis state (core.Genesis.ToBlock ->
// ApplyPrecompileActivations with no parent), which changes the genesis hash.
// A recorded network keeps its hash, so each activation lands after genesis.
func TestRecordedUpgradesActivateAfterGenesis(t *testing.T) {
	for _, network := range recordedNetworks {
		t.Run(network, func(t *testing.T) {
			var g struct {
				CChainGenesis json.RawMessage `json:"cChainGenesis"`
			}
			readEmbedded(t, network, "genesis.json", &g)
			doc := g.CChainGenesis
			var s string
			if json.Unmarshal(doc, &s) == nil {
				doc = json.RawMessage(s)
			}
			var c struct {
				Timestamp string `json:"timestamp"`
			}
			if err := json.Unmarshal(doc, &c); err != nil {
				t.Fatalf("%s cChainGenesis: %v", network, err)
			}
			ts, err := strconv.ParseUint(strings.TrimPrefix(c.Timestamp, "0x"), 16, 64)
			if err != nil {
				t.Fatalf("%s cChainGenesis timestamp %q: %v", network, c.Timestamp, err)
			}
			keys, times := upgradeTimes(t, network)
			for i, at := range times {
				if at <= ts {
					t.Errorf("%s activates at %d, at or before C genesis %d", keys[i], at, ts)
				}
			}
		})
	}
}
