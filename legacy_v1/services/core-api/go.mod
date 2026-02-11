module github.com/tursucu/report.gg/services/core-api

go 1.24.0

require (
	github.com/99designs/gqlgen v0.17.44
	github.com/redis/go-redis/v9 v9.17.3
	github.com/vektah/gqlparser/v2 v2.5.31
	go.mongodb.org/mongo-driver v1.17.7
)

require (
	github.com/agnivade/levenshtein v1.2.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/golang/snappy v0.0.4 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.0 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/klauspost/compress v1.16.7 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/montanaflynn/stats v0.7.1 // indirect
	github.com/sosodev/duration v1.3.1 // indirect
	github.com/xdg-go/pbkdf2 v1.0.0 // indirect
	github.com/xdg-go/scram v1.1.2 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	golang.org/x/crypto v0.46.0 // indirect
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/text v0.33.0 // indirect
	golang.org/x/time v0.9.0 // indirect
)

require (
	github.com/rs/cors v1.11.1
	github.com/tursucu/report.gg/pkg/analysis v0.0.0-00010101000000-000000000000
	github.com/tursucu/report.gg/pkg/riot v0.0.0-00010101000000-000000000000
)

replace github.com/tursucu/report.gg/pkg/riot => ../../pkg/riot

replace github.com/tursucu/report.gg/pkg/analysis => ../../pkg/analysis
