module lux.network/genesis/builder

go 1.26.8

// Builder tier — uses lux.network/utxo / vm / database / proto for
// chain-genesis construction. Kept SEPARATE so downstream consumers
// that only need genesis data types (luxd v1.23.x line, indexers)
// don't pull these heavy deps.

require (
	lux.network/address v1.1.3
	lux.network/constants v1.6.6
	lux.network/container v0.2.6
	lux.network/crypto v1.20.14
	lux.network/formatting v1.0.1
	lux.network/genesis v1.16.26
	lux.network/ids v1.3.5
	lux.network/math v1.5.4
	lux.network/proto v1.4.13
	lux.network/utxo v0.3.7
	lux.network/vm v1.3.22
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/Microsoft/go-winio v0.6.2 // indirect
	github.com/btcsuite/btcd/btcutil v1.1.6 // indirect
	github.com/cenkalti/backoff v2.2.1+incompatible // indirect
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/gorilla/rpc v1.2.1 // indirect
	github.com/grandcat/zeroconf v1.0.0 // indirect
	github.com/holiman/uint256 v1.3.2 // indirect
	github.com/klauspost/compress v1.18.5 // indirect
	lux.network/accel v1.3.4 // indirect
	lux.network/api v1.0.12 // indirect
	lux.network/atomic v1.1.1 // indirect
	lux.network/cache v1.3.6 // indirect
	lux.network/codec v1.2.3 // indirect
	lux.network/compress v0.1.4 // indirect
	lux.network/concurrent v0.1.3 // indirect
	lux.network/consensus v1.36.96 // indirect
	lux.network/database v1.21.6 // indirect
	lux.network/geth v1.20.4 // indirect
	lux.network/go-bip32 v1.1.3 // indirect
	lux.network/go-bip39 v1.2.2 // indirect
	lux.network/keychain v1.0.2 // indirect
	lux.network/log v1.6.4 // indirect
	lux.network/math/big v0.1.1 // indirect
	lux.network/mdns v0.2.2 // indirect
	lux.network/metric v1.11.4 // indirect
	lux.network/mock v0.2.1 // indirect
	lux.network/ordering v0.0.1 // indirect
	lux.network/p2p v1.22.4 // indirect
	lux.network/pq v1.1.3 // indirect
	lux.network/rpc v1.1.3 // indirect
	lux.network/runtime v1.3.3 // indirect
	lux.network/sampler v1.2.1 // indirect
	lux.network/timer v1.0.2 // indirect
	lux.network/tls v1.1.3 // indirect
	lux.network/utils v1.3.4 // indirect
	lux.network/validators v1.3.6 // indirect
	lux.network/version v1.1.3 // indirect
	lux.network/warp v1.24.3 // indirect
	lux.network/zap v1.2.12 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/miekg/dns v1.1.72 // indirect
	github.com/mr-tron/base58 v1.2.0 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/supranational/blst v0.3.16 // indirect
	go.uber.org/mock v0.6.0 // indirect
	golang.org/x/crypto v0.52.0 // indirect
	golang.org/x/exp v0.0.0-20260312153236-7ab1446f8b90 // indirect
	golang.org/x/mod v0.36.0 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/sys v0.45.0 // indirect
	golang.org/x/text v0.37.0 // indirect
	golang.org/x/tools v0.45.0 // indirect
	gonum.org/v1/gonum v0.17.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260401024825-9d38bb4040a9 // indirect
	google.golang.org/grpc v1.81.1 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
