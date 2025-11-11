module github.com/ticketon-hl/workers/booking

go 1.24.1

require (
	github.com/caarlos0/env/v11 v11.3.1
	github.com/ticketon-hl/network-utils v0.0.0-20250928164556-2a24b307b04a
	github.com/ticketon-hl/shared v0.0.5
	github.com/ticketon-hl/worker-utils v0.0.0
	google.golang.org/grpc v1.76.0
)

require (
	github.com/Masterminds/squirrel v1.5.4 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.7.6 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/lann/builder v0.0.0-20180802200727-47ae307949d0 // indirect
	github.com/lann/ps v0.0.0-20150810152359-62de8c46ede0 // indirect
	golang.org/x/crypto v0.40.0 // indirect
	golang.org/x/net v0.42.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
	golang.org/x/sys v0.34.0 // indirect
	golang.org/x/text v0.27.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250804133106-a7a43d27e69b // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace github.com/ticketon-hl/worker-utils v0.0.0 => ../../worker-utils

replace github.com/ticketon-hl/shared => ../../shared

replace github.com/ticketon-hl/network-utils => ../../network-utils
