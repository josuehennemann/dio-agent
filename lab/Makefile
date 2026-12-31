# Funciona mesmo se os módulos estiverem desligados na sua máquina
export GO111MODULE := on

.PHONY: build test login-vulnerable login-secure hostile crawler-vulnerable crawler-secure api-vulnerable api-secure clean

# Compila todos os programas em bin/
build:
	go build -o bin/ ./cmd/...

# Verifica e testa as versões seguras
test:
	go vet ./...
	go test ./...

# Pedem usuário e senha; não precisam do hostile
login-vulnerable login-secure: build
	./bin/$@

# Sobe os servidores hostis (deixe rodando em um terminal)
hostile: build
	./bin/hostile

# Rode em outro terminal, com o hostile no ar
crawler-vulnerable crawler-secure api-vulnerable: build
	./bin/$@

api-secure: build
	PARTNER_API_KEY=chave-falsa-de-laboratorio ./bin/$@

clean:
	rm -rf bin
