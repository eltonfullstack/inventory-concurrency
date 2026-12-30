# inventory-concurrency

gofmt -w .
gofmt -l .
go vet ./...
go test ./...
staticcheck ./... Verifica (Código desnecessário, condições suspeitas, erros de utilização de APIs, problemas de qualidades e possiveis BUGs) (go install honnef.co/go/tools/cmd/staticcheck@latest)

govulncheck ./... (Verifica se o código utiliza dependencias com vulnerabilidades conhecidas)

go mod tidy
go mod verify
go list -m all
go test -race ./...
go build ./...