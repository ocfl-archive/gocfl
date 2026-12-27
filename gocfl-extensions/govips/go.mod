module github.com/ocfl-archive/gocfl/gocfl-extensions/govips

go 1.27.4

require (
	emperror.dev/errors v0.8.1
	github.com/davidbyttow/govips/v2 v2.20.0
	github.com/ocfl-archive/gocfl/gocfl-core v0.0.2
	github.com/ocfl-archive/gocfl/gocfl-extensions v0.0.2
	github.com/stretchr/testify v1.12.1
)

require (
	emperror.dev/emperror v0.33.0 // indirect
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgraph-io/badger/v4 v4.9.6 // indirect
	github.com/dgraph-io/ristretto/v2 v2.4.2 // indirect
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/certificate-transparency-go v1.5.0 // indirect
	github.com/google/flatbuffers v26.12.11+incompatible // indirect
	github.com/google/go-tpm v0.9.8 // indirect
	github.com/google/shlex v0.0.0-20191202100458-e7afc7fbc510 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/je4/goffmpeg v0.0.0-20220114092308-33ab9986404d // indirect
	github.com/je4/trustutil/v3 v3.0.4 // indirect
	github.com/je4/utils/v2 v2.0.74 // indirect
	github.com/jotadrilo/exif v0.1.0 // indirect
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/maypok86/otter/v2 v2.4.0 // indirect
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	github.com/ocfl-archive/error v1.0.5 // indirect
	github.com/ocfl-archive/filesystem v1.0.23 // indirect
	github.com/ocfl-archive/indexer/v3 v3.0.55 // indirect
	github.com/op/go-logging v0.0.0-20160315200505-970db520ece7 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/pkg/sftp v1.13.13 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/richardlehane/characterize v1.0.0 // indirect
	github.com/richardlehane/match v1.0.5 // indirect
	github.com/richardlehane/mscfb v1.0.10 // indirect
	github.com/richardlehane/msoleps v1.0.6 // indirect
	github.com/richardlehane/siegfried v1.11.9 // indirect
	github.com/richardlehane/xmldetect v1.0.2 // indirect
	github.com/ross-spencer/spargo v0.4.1 // indirect
	github.com/ross-spencer/wikiprov v1.0.0 // indirect
	github.com/rs/zerolog v1.35.1 // indirect
	github.com/smallstep/certinfo v1.18.0 // indirect
	github.com/tamerh/xml-stream-parser v1.5.0 // indirect
	github.com/tamerh/xpath v1.0.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.step.sm/crypto v0.96.1 // indirect
	go.ub.unibas.ch/cloud/certloader/v3 v3.0.3 // indirect
	go.ub.unibas.ch/cloud/minivaultclient v1.0.16 // indirect
	go.ub.unibas.ch/config v0.0.0-20261209124512-ca0393ab809b // indirect
	go.uber.org/atomic v1.12.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/exp v0.0.0-20261221221335-b60be12c2001 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/gographics/imagick.v3 v3.7.3 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
)

// The optional module and the core API must be released together.
replace (
	github.com/ocfl-archive/gocfl/gocfl-core => ../../gocfl-core
	github.com/ocfl-archive/gocfl/gocfl-extensions => ..
)
