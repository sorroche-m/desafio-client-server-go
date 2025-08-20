# Variáveis
SERVER_DIR=server
CLIENT_DIR=client

SERVER_BIN=server/bin/server
CLIENT_BIN=client/bin/client

.PHONY: all server client clean

all: server client

server:
	@echo "Compilando servidor..."
	@mkdir -p $(SERVER_DIR)/bin
	go build -o $(SERVER_BIN) $(SERVER_DIR)/main.go

client:
	@echo "Compilando cliente..."
	@mkdir -p $(CLIENT_DIR)/bin
	go build -o $(CLIENT_BIN) $(CLIENT_DIR)/main.go

clean:
	@echo "Removendo binários..."
	rm -rf server/bin client/bin
