module lux.network/genesis/pkg/genesis/security

go 1.27.1

// Security tier — uses luxfi/consensus for ChainSecurityProfile
// verification. Kept SEPARATE so downstream consumers that only
// need genesis data types don't pull luxfi/consensus + its
// post-quantum threshold deps.

require (
	lux.network/consensus v1.36.99
	lux.network/genesis v1.16.28-0.20261217234006-2b6bbef66c2f
)

require (
	github.com/btcsuite/btcd/btcutil v1.1.6 // indirect
	github.com/cenkalti/backoff v2.2.1+incompatible // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.1-0.20241114170450-2d3c2a9cc518 // indirect
	github.com/gorilla/rpc v1.2.1 // indirect
	github.com/grandcat/zeroconf v1.0.0 // indirect
	github.com/holiman/uint256 v1.3.2 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.22 // indirect
	github.com/miekg/dns v1.1.72 // indirect
	github.com/mr-tron/base58 v1.3.0 // indirect
	github.com/supranational/blst v0.3.16 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel v1.44.0 // indirect
	go.opentelemetry.io/otel/log v0.20.0 // indirect
	go.opentelemetry.io/otel/metric v1.44.0 // indirect
	go.opentelemetry.io/otel/sdk v1.44.0 // indirect
	go.opentelemetry.io/otel/sdk/log v0.20.0 // indirect
	go.opentelemetry.io/otel/trace v1.44.0 // indirect
	go.uber.org/mock v0.6.0 // indirect
	golang.org/x/crypto v0.53.0 // indirect
	golang.org/x/exp v0.0.0-20260529124908-c761662dc8c9 // indirect
	golang.org/x/mod v0.36.0 // indirect
	golang.org/x/net v0.55.0 // indirect
	golang.org/x/sync v0.21.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/tools v0.45.0 // indirect
	gonum.org/v1/gonum v0.17.0 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.2.1 // indirect
	lux.network/accel v1.3.4 // indirect
	lux.network/address v1.1.3 // indirect
	lux.network/cache v1.3.7 // indirect
	lux.network/constants v1.6.7 // indirect
	lux.network/container v0.2.7 // indirect
	lux.network/crypto v1.20.18 // indirect
	lux.network/geth v1.20.7 // indirect
	lux.network/go-bip32 v1.1.3 // indirect
	lux.network/go-bip39 v1.2.2 // indirect
	lux.network/ids v1.3.6 // indirect
	lux.network/light v1.0.2 // indirect
	lux.network/log v1.6.5 // indirect
	lux.network/math v1.5.6 // indirect
	lux.network/mdns v0.2.2 // indirect
	lux.network/metric v1.11.5 // indirect
	lux.network/mock v0.2.1 // indirect
	lux.network/rpc v1.1.3 // indirect
	lux.network/sampler v1.2.1 // indirect
	lux.network/tls v1.1.3 // indirect
	lux.network/zap v1.2.13 // indirect
)
