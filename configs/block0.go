// Copyright (C) 2019-2026, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package configs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"golang.org/x/crypto/sha3"
)

// Block0Summary is the deterministic block-0 identity computed directly from
// an EVM genesis JSON document (MPT state root + RLP-encoded block-0 header
// Keccak-256 hash), matching luxfi/evm's core.Genesis.ToBlock() rules.
type Block0Summary struct {
	ChainID    uint64
	Block0Hash [32]byte
	StateRoot  [32]byte
}

// ComputeGenesisBlock0 parses an EVM genesis JSON document and computes its
// chain ID, state trie root, and block-0 header hash without importing geth
// or consensus packages.
func ComputeGenesisBlock0(evmGenesisJSON []byte) (Block0Summary, error) {
	var g evmGenesisDoc
	if err := json.Unmarshal(evmGenesisJSON, &g); err != nil {
		return Block0Summary{}, fmt.Errorf("parse EVM genesis JSON: %w", err)
	}
	if g.Config == nil || g.Config.ChainID == 0 {
		return Block0Summary{}, fmt.Errorf("EVM genesis missing non-zero config.chainId")
	}

	accEntries := make([][2][]byte, 0, len(g.Alloc))
	for addrHex, acc := range g.Alloc {
		addrBytes, err := decodeHexBytes(addrHex)
		if err != nil {
			return Block0Summary{}, fmt.Errorf("decode alloc address %q: %w", addrHex, err)
		}
		if len(addrBytes) > 20 {
			return Block0Summary{}, fmt.Errorf("alloc address %q exceeds 20 bytes", addrHex)
		}
		addr20 := make([]byte, 20)
		copy(addr20[20-len(addrBytes):], addrBytes)

		bal, err := parseHexOrDecBig(acc.Balance)
		if err != nil {
			return Block0Summary{}, fmt.Errorf("parse balance for %q: %w", addrHex, err)
		}
		nonceBig, err := parseHexOrDecBig(acc.Nonce)
		if err != nil {
			return Block0Summary{}, fmt.Errorf("parse nonce for %q: %w", addrHex, err)
		}
		code, err := decodeHexBytes(acc.Code)
		if err != nil {
			return Block0Summary{}, fmt.Errorf("parse code for %q: %w", addrHex, err)
		}

		codeHash := emptyCodeHash
		if len(code) > 0 {
			codeHash = keccak256(code)
		}
		storRoot := emptyTrieRoot
		if len(acc.Storage) > 0 {
			storEntries := make([][2][]byte, 0, len(acc.Storage))
			for kHex, vHex := range acc.Storage {
				kb, err := decodeHexBytes(kHex)
				if err != nil {
					return Block0Summary{}, fmt.Errorf("parse storage key %q: %w", kHex, err)
				}
				if len(kb) > 32 {
					return Block0Summary{}, fmt.Errorf("storage key %q exceeds 32 bytes", kHex)
				}
				k32 := make([]byte, 32)
				copy(k32[32-len(kb):], kb)

				vb, err := decodeHexBytes(vHex)
				if err != nil {
					return Block0Summary{}, fmt.Errorf("parse storage value %q: %w", vHex, err)
				}
				vb = bytes.TrimLeft(vb, "\x00")
				if len(vb) == 0 {
					continue
				}
				storEntries = append(storEntries, [2][]byte{k32, rlpBytes(vb)})
			}
			storRoot = secureTrieRoot(storEntries)
		}

		if nonceBig.Sign() == 0 && bal.Sign() == 0 && len(code) == 0 && len(acc.Storage) == 0 {
			continue
		}
		accRLP := rlpList([][]byte{
			rlpUint64(nonceBig.Uint64()),
			rlpBigInt(bal),
			rlpBytes(storRoot[:]),
			rlpBytes(codeHash[:]),
		})
		accEntries = append(accEntries, [2][]byte{addr20, accRLP})
	}
	stateRoot := secureTrieRoot(accEntries)

	parentHash, err := decodeFixedBytes(g.ParentHash, 32)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse parentHash: %w", err)
	}
	coinbase, err := decodeFixedBytes(g.Coinbase, 20)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse coinbase: %w", err)
	}
	mixHash, err := decodeFixedBytes(g.MixHash, 32)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse mixHash: %w", err)
	}
	extra, err := decodeHexBytes(g.ExtraData)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse extraData: %w", err)
	}
	diff, err := parseHexOrDecBig(g.Difficulty)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse difficulty: %w", err)
	}
	num, err := parseHexOrDecBig(g.Number)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse number: %w", err)
	}
	gasLimitBig, err := parseHexOrDecBig(g.GasLimit)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse gasLimit: %w", err)
	}
	gasLimit := gasLimitBig.Uint64()
	if gasLimit == 0 {
		gasLimit = 5000
	}
	gasUsedBig, err := parseHexOrDecBig(g.GasUsed)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse gasUsed: %w", err)
	}
	tsBig, err := parseHexOrDecBig(g.Timestamp)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse timestamp: %w", err)
	}
	ts := tsBig.Uint64()
	nonceBig, err := parseHexOrDecBig(g.Nonce)
	if err != nil {
		return Block0Summary{}, fmt.Errorf("parse nonce: %w", err)
	}
	nonce8 := make([]byte, 8)
	nb := nonceBig.Bytes()
	if len(nb) > 8 {
		return Block0Summary{}, fmt.Errorf("nonce exceeds 8 bytes")
	}
	copy(nonce8[8-len(nb):], nb)
	bloom := make([]byte, 256)

	var baseFee *big.Int
	if g.BaseFeePerGas != "" {
		baseFee, err = parseHexOrDecBig(g.BaseFeePerGas)
		if err != nil {
			return Block0Summary{}, fmt.Errorf("parse baseFeePerGas: %w", err)
		}
	} else if g.Config.LondonBlock != nil && *g.Config.LondonBlock == 0 {
		baseFee = big.NewInt(1_000_000_000)
	} else if g.Config.EVMTimestamp != nil && *g.Config.EVMTimestamp <= ts && g.Config.FeeConfig != nil && g.Config.FeeConfig.MinBaseFee != nil {
		baseFee = g.Config.FeeConfig.MinBaseFee
	}

	fields := [][]byte{
		rlpBytes(parentHash),
		rlpBytes(emptyUncleHash[:]),
		rlpBytes(coinbase),
		rlpBytes(stateRoot[:]),
		rlpBytes(emptyTrieRoot[:]),
		rlpBytes(emptyTrieRoot[:]),
		rlpBytes(bloom),
		rlpBigInt(diff),
		rlpBigInt(num),
		rlpUint64(gasLimit),
		rlpUint64(gasUsedBig.Uint64()),
		rlpUint64(ts),
		rlpBytes(extra),
		rlpBytes(mixHash),
		rlpBytes(nonce8),
	}
	if baseFee != nil {
		fields = append(fields, rlpBigInt(baseFee))
	}

	// Matches luxfi/evm core/genesis.go:468-503:
	// - SkipPostMergeFields opts out of all post-merge header fields.
	// - Shanghai alone omits WithdrawalsHash at block 0.
	// - Cancun active at block 0 populates WithdrawalsHash, BlobGasUsed,
	//   ExcessBlobGas, and ParentBeaconRoot.
	if !g.SkipPostMergeFields {
		isCancun := g.Config.CancunTime != nil && *g.Config.CancunTime <= ts
		isPrague := g.Config.PragueTime != nil && *g.Config.PragueTime <= ts
		if isCancun {
			fields = append(fields,
				rlpBytes(emptyTrieRoot[:]),
				rlpUint64(0),
				rlpUint64(0),
				rlpBytes(make([]byte, 32)),
			)
		}
		if isPrague {
			h := sha256.Sum256(nil)
			fields = append(fields, rlpBytes(h[:]))
		}
	}

	return Block0Summary{
		ChainID:    g.Config.ChainID,
		Block0Hash: keccak256(rlpList(fields)),
		StateRoot:  stateRoot,
	}, nil
}

type evmGenesisAccount struct {
	Balance string            `json:"balance"`
	Code    string            `json:"code"`
	Nonce   string            `json:"nonce"`
	Storage map[string]string `json:"storage"`
}

type evmGenesisConfig struct {
	ChainID      uint64  `json:"chainId"`
	LondonBlock  *uint64 `json:"londonBlock"`
	ShanghaiTime *uint64 `json:"shanghaiTime"`
	CancunTime   *uint64 `json:"cancunTime"`
	PragueTime   *uint64 `json:"pragueTime"`
	EVMTimestamp *uint64 `json:"evmTimestamp"`
	FeeConfig    *struct {
		MinBaseFee *big.Int `json:"minBaseFee"`
	} `json:"feeConfig"`
}

type evmGenesisDoc struct {
	Config              *evmGenesisConfig            `json:"config"`
	Nonce               string                       `json:"nonce"`
	Timestamp           string                       `json:"timestamp"`
	ExtraData           string                       `json:"extraData"`
	GasLimit            string                       `json:"gasLimit"`
	Difficulty          string                       `json:"difficulty"`
	MixHash             string                       `json:"mixHash"`
	Coinbase            string                       `json:"coinbase"`
	Alloc               map[string]evmGenesisAccount `json:"alloc"`
	BaseFeePerGas       string                       `json:"baseFeePerGas"`
	Number              string                       `json:"number"`
	GasUsed             string                       `json:"gasUsed"`
	ParentHash          string                       `json:"parentHash"`
	SkipPostMergeFields bool                         `json:"skipPostMergeFields"`
}

var (
	emptyTrieRoot  = keccak256([]byte{0x80})
	emptyCodeHash  = keccak256(nil)
	emptyUncleHash = keccak256(rlpList(nil))
)

func keccak256(chunks ...[]byte) [32]byte {
	h := sha3.NewLegacyKeccak256()
	for _, c := range chunks {
		h.Write(c)
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}

func rlpBytes(b []byte) []byte {
	if len(b) == 1 && b[0] < 0x80 {
		return b
	}
	return append(rlpLen(len(b), 0x80), b...)
}

func rlpUint64(v uint64) []byte {
	if v == 0 {
		return []byte{0x80}
	}
	var buf [8]byte
	n := 0
	for x := v; x > 0; x >>= 8 {
		n++
	}
	for i := n - 1; i >= 0; i-- {
		buf[i] = byte(v)
		v >>= 8
	}
	return rlpBytes(buf[:n])
}

func rlpBigInt(v *big.Int) []byte {
	if v == nil || v.Sign() == 0 {
		return []byte{0x80}
	}
	return rlpBytes(v.Bytes())
}

func rlpList(items [][]byte) []byte {
	var body []byte
	for _, it := range items {
		body = append(body, it...)
	}
	return append(rlpLen(len(body), 0xc0), body...)
}

func rlpLen(n int, offset byte) []byte {
	if n < 56 {
		return []byte{offset + byte(n)}
	}
	var lenBytes []byte
	for x := n; x > 0; x >>= 8 {
		lenBytes = append([]byte{byte(x)}, lenBytes...)
	}
	return append([]byte{offset + 55 + byte(len(lenBytes))}, lenBytes...)
}

type trieKV struct {
	key []byte
	val []byte
}

func bytesToNibbles(b []byte) []byte {
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[2*i] = c >> 4
		out[2*i+1] = c & 0x0f
	}
	return out
}

func compactPath(nibbles []byte, leaf bool) []byte {
	flag := byte(0)
	if leaf {
		flag = 2
	}
	var out []byte
	if len(nibbles)%2 == 1 {
		out = append(out, ((flag+1)<<4)|nibbles[0])
		nibbles = nibbles[1:]
	} else {
		out = append(out, flag<<4)
	}
	for i := 0; i < len(nibbles); i += 2 {
		out = append(out, (nibbles[i]<<4)|nibbles[i+1])
	}
	return out
}

func trieHashOrRaw(encoded []byte) []byte {
	if len(encoded) < 32 {
		return encoded
	}
	h := keccak256(encoded)
	return rlpBytes(h[:])
}

func buildTrieNode(items []trieKV, depth int) []byte {
	if len(items) == 0 {
		return []byte{0x80}
	}
	if len(items) == 1 {
		encoded := rlpList([][]byte{
			rlpBytes(compactPath(items[0].key[depth:], true)),
			rlpBytes(items[0].val),
		})
		return trieHashOrRaw(encoded)
	}
	lcp := len(items[0].key) - depth
	for _, it := range items[1:] {
		k := it.key[depth:]
		i := 0
		for i < lcp && i < len(k) && k[i] == items[0].key[depth+i] {
			i++
		}
		lcp = i
	}
	if lcp > 0 {
		child := buildTrieNode(items, depth+lcp)
		encoded := rlpList([][]byte{
			rlpBytes(compactPath(items[0].key[depth:depth+lcp], false)),
			child,
		})
		return trieHashOrRaw(encoded)
	}
	var children [16][]trieKV
	var val []byte
	for _, it := range items {
		if depth == len(it.key) {
			val = it.val
		} else {
			children[it.key[depth]] = append(children[it.key[depth]], it)
		}
	}
	elems := make([][]byte, 17)
	for i := 0; i < 16; i++ {
		if len(children[i]) == 0 {
			elems[i] = []byte{0x80}
		} else {
			elems[i] = buildTrieNode(children[i], depth+1)
		}
	}
	if val == nil {
		elems[16] = []byte{0x80}
	} else {
		elems[16] = rlpBytes(val)
	}
	return trieHashOrRaw(rlpList(elems))
}

func secureTrieRoot(entries [][2][]byte) [32]byte {
	if len(entries) == 0 {
		return emptyTrieRoot
	}
	items := make([]trieKV, 0, len(entries))
	for _, e := range entries {
		hk := keccak256(e[0])
		items = append(items, trieKV{key: bytesToNibbles(hk[:]), val: e[1]})
	}
	sort.Slice(items, func(i, j int) bool {
		return bytes.Compare(items[i].key, items[j].key) < 0
	})
	if len(items) == 1 {
		encoded := rlpList([][]byte{
			rlpBytes(compactPath(items[0].key, true)),
			rlpBytes(items[0].val),
		})
		return keccak256(encoded)
	}
	node := buildTrieNode(items, 0)
	if len(node) == 33 && node[0] == 0xa0 {
		var out [32]byte
		copy(out[:], node[1:])
		return out
	}
	return keccak256(node)
}

func decodeHexBytes(s string) ([]byte, error) {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	if s == "" {
		return nil, nil
	}
	if len(s)%2 == 1 {
		s = "0" + s
	}
	return hex.DecodeString(s)
}

func decodeFixedBytes(s string, size int) ([]byte, error) {
	out := make([]byte, size)
	if s == "" {
		return out, nil
	}
	b, err := decodeHexBytes(s)
	if err != nil {
		return nil, err
	}
	if len(b) > size {
		return nil, fmt.Errorf("value %q exceeds %d bytes", s, size)
	}
	copy(out[size-len(b):], b)
	return out, nil
}

func parseHexOrDecBig(s string) (*big.Int, error) {
	if s == "" || s == "0x" || s == "0X" {
		return big.NewInt(0), nil
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		v, ok := new(big.Int).SetString(s[2:], 16)
		if !ok {
			return nil, fmt.Errorf("invalid hex quantity %q", s)
		}
		return v, nil
	}
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("invalid decimal quantity %q", s)
	}
	return v, nil
}
