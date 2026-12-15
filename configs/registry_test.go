// Copyright (C) 2019-2026, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package configs

import (
	"encoding/hex"
	"testing"

	"github.com/luxfi/ids"
)

// TestCanonicalRegistryValidatesAll9Environments verifies the complete 3x3
// matrix ({lux, hanzo, zoo} x {mainnet, testnet, devnet}) has zero collisions
// across (family, environment), evm_chain_id, chain_id_32, signing_domain, and
// genesis_block0_hash, and reproduces every block-0 hash and state root from
// the embedded genesis JSON documents.
func TestCanonicalRegistryValidatesAll9Environments(t *testing.T) {
	if err := ValidateRegistry(); err != nil {
		t.Fatalf("ValidateRegistry() failed: %v", err)
	}

	reg, err := CanonicalRegistry()
	if err != nil {
		t.Fatalf("CanonicalRegistry(): %v", err)
	}
	if len(reg.Environments) != 9 {
		t.Fatalf("got %d environments, want 9", len(reg.Environments))
	}

	for _, fam := range []NetworkFamily{FamilyLux, FamilyHanzo, FamilyZoo} {
		for _, env := range []string{"mainnet", "testnet", "devnet"} {
			spec, ok := LookupEnvironment(fam, env)
			if !ok {
				t.Fatalf("missing canonical environment (%s, %s)", fam, env)
			}
			byID, ok := LookupEnvironmentByEVMChainID(spec.EVMChainID)
			if !ok {
				t.Fatalf("LookupEnvironmentByEVMChainID(%d) returned false", spec.EVMChainID)
			}
			if byID.Family != fam || byID.Environment != env {
				t.Fatalf("LookupEnvironmentByEVMChainID(%d) = %s/%s, want %s/%s",
					spec.EVMChainID, byID.Family, byID.Environment, fam, env)
			}
			if wantID, ok := EVMChainIDFor(string(fam), env); !ok || wantID != spec.EVMChainID {
				t.Fatalf("EVMChainIDFor(%s, %s) = (%d, %v), want (%d, true)",
					fam, env, wantID, ok, spec.EVMChainID)
			}
		}
	}
}

// TestCanonicalRegistryGenesisHashRegression pins every frozen block-0 hash,
// state root, network ID, EVM chain ID, and P-Chain blockchain ID (where
// recorded) so an accidental edit to any genesis file fails immediately.
func TestCanonicalRegistryGenesisHashRegression(t *testing.T) {
	cases := []struct {
		family     NetworkFamily
		env        string
		networkID  uint32
		evmChainID uint64
		block0Hash string
		stateRoot  string
		pchainCB58 string
		signingDom string
	}{
		{
			family:     FamilyLux,
			env:        "mainnet",
			networkID:  1,
			evmChainID: 96369,
			block0Hash: "0x3f4fa2a0b0ce089f52bf0ae9199c75ffdd76ecafc987794050cb0d286f1ec61e",
			stateRoot:  "0x2d1cedac263020c5c56ef962f6abe0da1f5217bdc6468f8c9258a0ea23699e80",
			pchainCB58: "2Hx3UMuWA6mSQHwZ8SYcqnWUUAj4T3jHbD5HFFa1SiCdPq9TvU",
			signingDom: "lux:v1:lux:mainnet:net1:evm96369",
		},
		{
			family:     FamilyLux,
			env:        "testnet",
			networkID:  2,
			evmChainID: 96368,
			block0Hash: "0x1c5fe37764b8bc146dc88bc1c2e0259cd8369b07a06439bcfa1782b5d4fb0995",
			stateRoot:  "0x2d1cedac263020c5c56ef962f6abe0da1f5217bdc6468f8c9258a0ea23699e80",
			pchainCB58: "5kjSQWfw5GTuyxX5jxwaugpB2DAawsqtCfW8riWpwrFBuWZMi",
			signingDom: "lux:v1:lux:testnet:net2:evm96368",
		},
		{
			family:     FamilyLux,
			env:        "devnet",
			networkID:  3,
			evmChainID: 96367,
			block0Hash: "0x10675b7751fe8aa5ea634e7516ef4206daf982a4b472cf5a505f45b300310aad",
			stateRoot:  "0xaeef4d294f43ca6f6d0420de6776be3c41b0b8ec2c6d4e0b16d036db483b8c00",
			signingDom: "lux:v1:lux:devnet:net3:evm96367",
		},
		{
			family:     FamilyHanzo,
			env:        "mainnet",
			networkID:  1,
			evmChainID: 36963,
			block0Hash: "0x67e2e39e0fb845d766ac377f8ecda5a0bcdfcbe45bbaa88be03125359678d03e",
			stateRoot:  "0x8427bd37c28895a45fb830c667f0705c57dba4a09a227c7b9aef27ca4a9dd1da",
			signingDom: "lux:v1:hanzo:mainnet:net1:evm36963",
		},
		{
			family:     FamilyHanzo,
			env:        "testnet",
			networkID:  2,
			evmChainID: 36962,
			block0Hash: "0xde3769d7ea9689757f55d7f56929061ee3a3cbce59ce7db2b14f3b7a87f5fdbb",
			stateRoot:  "0x24558437bb4598807cdc0ff3bf772787528ba408b33d6e757d279baf0bdbf57d",
			signingDom: "lux:v1:hanzo:testnet:net2:evm36962",
		},
		{
			family:     FamilyHanzo,
			env:        "devnet",
			networkID:  3,
			evmChainID: 36964,
			block0Hash: "0x6b7ad62025711020d236e9f4b9d9de49db5cab94564bf8380e5063415f75c77a",
			stateRoot:  "0xbcb50dbe24ba0b723cd18c902e50e737b0e53c4ffb5b1c1470a97380c4a852ba",
			signingDom: "lux:v1:hanzo:devnet:net3:evm36964",
		},
		{
			family:     FamilyZoo,
			env:        "mainnet",
			networkID:  1,
			evmChainID: 200200,
			block0Hash: "0x597bd8d7d122aa8c8995b724830ecad4a5820ebe89edf95bd592bf488f3a007a",
			stateRoot:  "0xd5d9f1257354fef7b5d6b824e039462cb953e602a9588242133eecbd6be4581c",
			signingDom: "lux:v1:zoo:mainnet:net1:evm200200",
		},
		{
			family:     FamilyZoo,
			env:        "testnet",
			networkID:  2,
			evmChainID: 200201,
			block0Hash: "0x0652fb2fde1460544a5893e5eba5095ff566861cbc87fcb1c73be2b81d6d1979",
			stateRoot:  "0x2d1cedac263020c5c56ef962f6abe0da1f5217bdc6468f8c9258a0ea23699e80",
			signingDom: "lux:v1:zoo:testnet:net2:evm200201",
		},
		{
			family:     FamilyZoo,
			env:        "devnet",
			networkID:  3,
			evmChainID: 200202,
			block0Hash: "0x3835aaa878b8fcb7ff3115eedfdbe614f451d49d56b927b337ad1fb5c76a8796",
			stateRoot:  "0xc3dcd6eeb95cb197762d4ac829c5dc25e863e8130006431822ef87904684fb84",
			signingDom: "lux:v1:zoo:devnet:net3:evm200202",
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.family)+"/"+tc.env, func(t *testing.T) {
			spec, ok := LookupEnvironment(tc.family, tc.env)
			if !ok {
				t.Fatalf("missing %s/%s in registry", tc.family, tc.env)
			}
			if spec.NetworkID != tc.networkID {
				t.Errorf("network_id = %d, want %d", spec.NetworkID, tc.networkID)
			}
			if spec.EVMChainID != tc.evmChainID {
				t.Errorf("evm_chain_id = %d, want %d", spec.EVMChainID, tc.evmChainID)
			}
			if spec.SigningDomain != tc.signingDom {
				t.Errorf("signing_domain = %q, want %q", spec.SigningDomain, tc.signingDom)
			}
			if tc.pchainCB58 != "" {
				if spec.PChainBlockchainID != tc.pchainCB58 {
					t.Errorf("pchain_blockchain_id = %q, want %q", spec.PChainBlockchainID, tc.pchainCB58)
				}
				id, err := ids.FromString(tc.pchainCB58)
				if err != nil {
					t.Fatalf("decode CB58 %q: %v", tc.pchainCB58, err)
				}
				wantHex := "0x" + hex.EncodeToString(id[:])
				if spec.ChainID32 != wantHex {
					t.Errorf("chain_id_32 = %s, want %s (from CB58 %s)", spec.ChainID32, wantHex, tc.pchainCB58)
				}
			}

			raw, err := GetEnvironmentEVMGenesis(tc.family, tc.env)
			if err != nil {
				t.Fatalf("GetEnvironmentEVMGenesis: %v", err)
			}
			blk0, err := ComputeGenesisBlock0(raw)
			if err != nil {
				t.Fatalf("ComputeGenesisBlock0: %v", err)
			}
			if blk0.ChainID != tc.evmChainID {
				t.Errorf("computed chainId = %d, want %d", blk0.ChainID, tc.evmChainID)
			}
			if got := "0x" + hex.EncodeToString(blk0.Block0Hash[:]); got != tc.block0Hash {
				t.Errorf("computed block0 = %s, want %s", got, tc.block0Hash)
			}
			if got := "0x" + hex.EncodeToString(blk0.StateRoot[:]); got != tc.stateRoot {
				t.Errorf("computed stateRoot = %s, want %s", got, tc.stateRoot)
			}
		})
	}
}
