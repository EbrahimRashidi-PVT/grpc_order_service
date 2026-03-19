module github.com/EbrahimRashidi-PVT/microservices/e2e

go 1.25.4

replace github.com/EbrahimRashidi-PVT/microservices/microservices-proto => ../microservices-proto

replace github.com/EbrahimRashidi-PVT/microservices/order => ../order

require (
	github.com/EbrahimRashidi-PVT/microservices/order v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.11.1
	google.golang.org/grpc v1.79.3
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/net v0.52.0 // indirect
	golang.org/x/sys v0.42.0 // indirect
	golang.org/x/text v0.35.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260311181403-84a4fc48630c // indirect
	google.golang.org/protobuf v1.36.11 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
