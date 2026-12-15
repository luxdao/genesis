// Copyright (C) 2019-2026, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package configs

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed registry.json registry/*.json
var embeddedRegistry embed.FS

// SecurityProfileRef identifies the pinned ChainSecurityProfile for an environment.
type SecurityProfileRef struct {
	Name           string `json:"name"`
	ProfileID      uint8  `json:"profile_id"`
	ProfileHashHex string `json:"profile_hash_hex"`
}

// EnvironmentSpec is one frozen entry in the canonical 9-environment manifest
// ({lux, hanzo, zoo} x {mainnet, testnet, devnet}).
type EnvironmentSpec struct {
	Family             NetworkFamily      `json:"family"`
	Environment        string             `json:"environment"`
	NetworkID          uint32             `json:"network_id"`
	EVMChainID         uint64             `json:"evm_chain_id"`
	ChainID32          string             `json:"chain_id_32"`
	PChainBlockchainID string             `json:"pchain_blockchain_id,omitempty"`
	GenesisBlock0Hash  string             `json:"genesis_block0_hash"`
	GenesisStateRoot   string             `json:"genesis_state_root"`
	SigningDomain      string             `json:"signing_domain"`
	SecurityProfile    SecurityProfileRef `json:"security_profile"`
	EVMGenesisSHA256   string             `json:"evm_genesis_sha256"`
	SourcePath         string             `json:"source_path"`
}

// EnvironmentRegistry is the root schema of configs/registry.json.
type EnvironmentRegistry struct {
	SchemaVersion int               `json:"schema_version"`
	Environments  []EnvironmentSpec `json:"environments"`
}

var (
	registryOnce sync.Once
	registryData *EnvironmentRegistry
	registryErr  error
)

// CanonicalRegistry returns a copy of the embedded 9-environment manifest
// ({lux, hanzo, zoo} x {mainnet, testnet, devnet}).
func CanonicalRegistry() (*EnvironmentRegistry, error) {
	registryOnce.Do(func() {
		raw, err := embeddedRegistry.ReadFile("registry.json")
		if err != nil {
			registryErr = fmt.Errorf("read embedded registry.json: %w", err)
			return
		}
		var reg EnvironmentRegistry
		if err := json.Unmarshal(raw, &reg); err != nil {
			registryErr = fmt.Errorf("parse embedded registry.json: %w", err)
			return
		}
		registryData = &reg
	})
	if registryErr != nil {
		return nil, registryErr
	}
	cp := &EnvironmentRegistry{
		SchemaVersion: registryData.SchemaVersion,
		Environments:  append([]EnvironmentSpec(nil), registryData.Environments...),
	}
	return cp, nil
}

// LookupEnvironment returns the canonical EnvironmentSpec for (family, env).
func LookupEnvironment(family NetworkFamily, env string) (*EnvironmentSpec, bool) {
	reg, err := CanonicalRegistry()
	if err != nil {
		return nil, false
	}
	fam, ok := ParseNetworkFamily(string(family))
	if !ok {
		return nil, false
	}
	wantEnv := strings.ToLower(env)
	for i := range reg.Environments {
		e := &reg.Environments[i]
		if e.Family == fam && e.Environment == wantEnv {
			out := *e
			return &out, true
		}
	}
	return nil, false
}

// LookupEnvironmentByEVMChainID returns the canonical EnvironmentSpec matching
// the given EIP-155 EVM chain ID.
func LookupEnvironmentByEVMChainID(evmChainID uint64) (*EnvironmentSpec, bool) {
	reg, err := CanonicalRegistry()
	if err != nil {
		return nil, false
	}
	for i := range reg.Environments {
		e := &reg.Environments[i]
		if e.EVMChainID == evmChainID {
			out := *e
			return &out, true
		}
	}
	return nil, false
}

// GetEnvironmentEVMGenesis returns the frozen EVM genesis JSON bytes for any
// of the 9 canonical environments.
//
// For Lux environments, the bytes come directly from the primary embedded tree
// (mainnet/genesis.json#cChainGenesis, testnet/genesis.json#cChainGenesis,
// devnet/cchain.json) so there is a single source of truth. For Hanzo and Zoo
// environments, the bytes come from the frozen snapshots embedded under
// configs/registry/.
func GetEnvironmentEVMGenesis(family NetworkFamily, env string) ([]byte, error) {
	spec, ok := LookupEnvironment(family, env)
	if !ok {
		return nil, fmt.Errorf("unknown canonical environment (%q, %q)", family, env)
	}
	if strings.HasSuffix(spec.SourcePath, "#cChainGenesis") {
		filePath := strings.TrimSuffix(spec.SourcePath, "#cChainGenesis")
		raw, err := embeddedGenesis.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", filePath, err)
		}
		var wrap struct {
			CChainGenesis string `json:"cChainGenesis"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return nil, fmt.Errorf("parse %s: %w", filePath, err)
		}
		if wrap.CChainGenesis == "" {
			return nil, fmt.Errorf("%s: empty cChainGenesis", filePath)
		}
		return []byte(wrap.CChainGenesis), nil
	}
	if strings.HasPrefix(spec.SourcePath, "registry/") {
		raw, err := embeddedRegistry.ReadFile(spec.SourcePath)
		if err != nil {
			return nil, fmt.Errorf("read embedded %s: %w", spec.SourcePath, err)
		}
		return raw, nil
	}
	raw, err := embeddedGenesis.ReadFile(spec.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("read embedded %s: %w", spec.SourcePath, err)
	}
	return raw, nil
}

// ValidateRegistry verifies every invariant of the 9-environment manifest:
// uniqueness of (family, env), evm_chain_id, chain_id_32, signing_domain, and
// genesis_block0_hash; agreement with the LP-018 chain ID map; exact SHA-256
// match of each embedded EVM genesis document; and deterministic block-0 hash
// and state-root verification.
func ValidateRegistry() error {
	reg, err := CanonicalRegistry()
	if err != nil {
		return err
	}
	if len(reg.Environments) != 9 {
		return fmt.Errorf("expected 9 canonical environments, got %d", len(reg.Environments))
	}

	seenPair := make(map[string]struct{}, 9)
	seenEVM := make(map[uint64]string, 9)
	seenChain32 := make(map[string]string, 9)
	seenDomain := make(map[string]string, 9)
	seenBlock0 := make(map[string]string, 9)

	for _, e := range reg.Environments {
		label := fmt.Sprintf("%s/%s", e.Family, e.Environment)

		if _, dup := seenPair[label]; dup {
			return fmt.Errorf("duplicate (family, environment): %s", label)
		}
		seenPair[label] = struct{}{}

		if prev, dup := seenEVM[e.EVMChainID]; dup {
			return fmt.Errorf("evm_chain_id collision %d between %s and %s", e.EVMChainID, prev, label)
		}
		seenEVM[e.EVMChainID] = label

		if prev, dup := seenChain32[e.ChainID32]; dup {
			return fmt.Errorf("chain_id_32 collision %s between %s and %s", e.ChainID32, prev, label)
		}
		seenChain32[e.ChainID32] = label

		if prev, dup := seenDomain[e.SigningDomain]; dup {
			return fmt.Errorf("signing_domain collision %q between %s and %s", e.SigningDomain, prev, label)
		}
		seenDomain[e.SigningDomain] = label

		if prev, dup := seenBlock0[e.GenesisBlock0Hash]; dup {
			return fmt.Errorf("genesis_block0_hash collision %s between %s and %s", e.GenesisBlock0Hash, prev, label)
		}
		seenBlock0[e.GenesisBlock0Hash] = label

		// Verify agreement with LP-018 canonical chain ID map.
		wantEVM, ok := EVMChainID(e.Family, e.NetworkID)
		if !ok || wantEVM != e.EVMChainID {
			return fmt.Errorf("%s: evm_chain_id %d disagrees with LP-018 map (%d, %v)", label, e.EVMChainID, wantEVM, ok)
		}

		// Verify 32-byte hex formats.
		for field, val := range map[string]string{
			"chain_id_32":         e.ChainID32,
			"genesis_block0_hash": e.GenesisBlock0Hash,
			"genesis_state_root":  e.GenesisStateRoot,
		} {
			if !isHex32(val) {
				return fmt.Errorf("%s: %s=%q is not a 0x-prefixed 32-byte hex value", label, field, val)
			}
		}

		// Verify security profile pin format (48-byte SHA3-384 hex).
		if e.SecurityProfile.ProfileID == 0 || len(e.SecurityProfile.ProfileHashHex) != 96 {
			return fmt.Errorf("%s: invalid security_profile pin %+v", label, e.SecurityProfile)
		}
		if _, err := hex.DecodeString(e.SecurityProfile.ProfileHashHex); err != nil {
			return fmt.Errorf("%s: invalid security_profile.profile_hash_hex: %w", label, err)
		}

		// Verify embedded EVM genesis document digest and block-0 computation.
		raw, err := GetEnvironmentEVMGenesis(e.Family, e.Environment)
		if err != nil {
			return fmt.Errorf("%s: load EVM genesis: %w", label, err)
		}
		sum := sha256.Sum256(raw)
		gotSHA := hex.EncodeToString(sum[:])
		if gotSHA != e.EVMGenesisSHA256 {
			return fmt.Errorf("%s: evm genesis sha256=%s, want %s", label, gotSHA, e.EVMGenesisSHA256)
		}

		blk0, err := ComputeGenesisBlock0(raw)
		if err != nil {
			return fmt.Errorf("%s: compute block 0: %w", label, err)
		}
		if blk0.ChainID != e.EVMChainID {
			return fmt.Errorf("%s: parsed config.chainId=%d, want %d", label, blk0.ChainID, e.EVMChainID)
		}
		gotBlock0 := "0x" + hex.EncodeToString(blk0.Block0Hash[:])
		if gotBlock0 != e.GenesisBlock0Hash {
			return fmt.Errorf("%s: computed block0=%s, want %s", label, gotBlock0, e.GenesisBlock0Hash)
		}
		gotRoot := "0x" + hex.EncodeToString(blk0.StateRoot[:])
		if gotRoot != e.GenesisStateRoot {
			return fmt.Errorf("%s: computed stateRoot=%s, want %s", label, gotRoot, e.GenesisStateRoot)
		}
	}
	return nil
}

func isHex32(s string) bool {
	if len(s) != 66 || !strings.HasPrefix(s, "0x") {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil
}
