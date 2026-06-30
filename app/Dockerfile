# Etapa 1: usa a imagem oficial do Go para compilar a aplicação
FROM golang:1.23 AS builder

# Define a pasta de trabalho dentro do container
WORKDIR /app

# Copia os arquivos do projeto para dentro do container
COPY . .

# Compila o servidor Go e gera um executável chamado http-server-projeto-korp
RUN go build -o http-server-projeto-korp main.go

# Etapa 2: usa uma imagem menor para executar a aplicação
FROM debian:bookworm-slim

# Define a pasta onde a aplicação ficará
WORKDIR /app

# Copia o executável criado na etapa anterior
COPY --from=builder /app/http-server-projeto-korp .

# Informa que a aplicação usa a porta 8080
EXPOSE 8080

# Comando que inicia o servidor
CMD ["./http-server-projeto-korp"]