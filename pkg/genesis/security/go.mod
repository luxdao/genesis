module lux.network/genesis/pkg/genesis/security

go 1.26.8

// Security tier — uses lux.network/consensus for ChainSecurityProfile
// verification. Kept SEPARATE so downstream consumers that only
// need genesis data types don't pull lux.network/consensus + its
// post-quantum threshold deps.


require (
	lux.network/consensus v1.36.96
	lux.network/genesis v1.16.26
)

require (
	github.com/btcsuite/btcd/btcutil v1.1.6 // indirect
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/gorilla/rpc v1.2.1 // indirect
	github.com/holiman/uint256 v1.3.2 // indirect
	lux.network/accel v1.3.4 // indirect
	lux.network/address v1.1.3 // indirect
	lux.network/cache v1.3.6 // indirect
	lux.network/codec v1.2.3 // indirect
	lux.network/constants v1.6.6 // indirect
	lux.network/container v0.2.6 // indirect
	lux.network/crypto v1.20.14 // indirect
	lux.network/geth v1.20.4 // indirect
	lux.network/go-bip32 v1.1.3 // indirect
	lux.network/go-bip39 v1.2.2 // indirect
	lux.network/ids v1.3.5 // indirect
	lux.network/log v1.6.4 // indirect
	lux.network/math v1.5.4 // indirect
	lux.network/math/big v0.1.1 // indirect
	lux.network/metric v1.11.4 // indirect
	lux.network/mock v0.2.1 // indirect
	lux.network/rpc v1.1.3 // indirect
	lux.network/sampler v1.2.1 // indirect
	lux.network/tls v1.1.3 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mr-tron/base58 v1.2.0 // indirect
	github.com/supranational/blst v0.3.16 // indirect
	go.uber.org/mock v0.6.0 // indirect
	golang.org/x/crypto v0.50.0 // indirect
	golang.org/x/exp v0.0.0-20260312153236-7ab1446f8b90 // indirect
	golang.org/x/net v0.52.0 // indirect
	golang.org/x/sys v0.43.0 // indirect
	golang.org/x/text v0.36.0 // indirect
	gonum.org/v1/gonum v0.17.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260401024825-9d38bb4040a9 // indirect
	google.golang.org/grpc v1.80.0 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
)
