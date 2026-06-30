# HTTP Server Projeto Korp

Desafio técnico desenvolvido para o processo seletivo da Korp.

## Objetivo

Construir um serviço HTTP em Golang utilizando Docker, NGINX, Prometheus, Grafana e Ansible.

## Tecnologias

- Golang
- Docker
- Docker Compose
- NGINX
- Prometheus
- Grafana
- Ansible
- WSL Ubuntu

## Estrutura do projeto

```
http-server-projeto-korp/
├── ansible/
├── app/
├── grafana/
├── nginx/
├── prometheus/
├── docker-compose.yml
└── README.md
```

## Funcionalidades

- API HTTP em Golang
- Endpoint GET `/projeto-korp`
- Resposta em JSON com horário UTC
- Containerização com Docker
- Proxy reverso utilizando NGINX
- Monitoramento com Prometheus
- Dashboard de métricas no Grafana
- Automação do ambiente com Ansible

## Endpoint

```
GET /projeto-korp
```

Resposta:

```json
{
  "nome": "Projeto Korp",
  "horario": "2026-06-30T20:56:36Z"
}
```

## Métricas

A aplicação expõe o endpoint:

```
/metrics
```

As principais métricas implementadas são:

- Total de requisições (`http_requests_total`)
- Disponibilidade da aplicação (`up`)

## Dashboard Grafana

O dashboard apresenta:

- Total de requisições
- Status da aplicação
- Requisições por minuto

## Como executar

Subir o ambiente:

```bash
docker compose up --build
```

Executar a automação:

```bash
cd ansible
sudo ansible-playbook -i inventory.ini playbook.yml
```

## Autor

Giully Fiorin