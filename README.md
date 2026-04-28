# E-commerce Microserviços

Sistema de e-commerce desenvolvido com arquitetura de microsserviços para a disciplina de Arquitetura de Software — UDESC Ibirama.

---

## Tecnologias utilizadas

| Serviço | Tecnologia | Porta |
|---|---|---|
| Serviço de Clientes | Go (Golang) + Gin + GORM | 8081 |
| Serviço de Produtos | Go (Golang) + Gin + GORM | 8082 |
| Serviço de Pedidos | Java Spring Boot + JPA + Hibernate | 8083 |
| Banco de Dados | PostgreSQL | 5432 |
| Orquestração | Docker + Docker Compose | — |

---

## Arquitetura
Cliente / Frontend
↓
API Gateway
↙    ↓    ↘
Clientes Produtos Pedidos
↘    ↓    ↙
PostgreSQL

Cada serviço é independente e se comunica via REST HTTP. Todos compartilham o mesmo banco de dados PostgreSQL.

---

## Pré-requisitos

- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Git](https://git-scm.com/)

---

## Como rodar o projeto

### 1. Clone o repositório

```bash
git clone https://github.com/jpedroparro/ecommerce-microservicos.git
cd ecommerce-microservicos
```

### 2. Suba todos os serviços com Docker Compose

```bash
docker-compose up --build
```

Aguarde todos os serviços iniciarem. Você verá as mensagens:
- `Banco conectado com sucesso!` — serviços Go
- `Started ServicoPedidosApplication` — serviço Java

### 3. Acesse os serviços

| Serviço | URL |
|---|---|
| Clientes | http://localhost:8081/clientes |
| Produtos | http://localhost:8082/produtos |
| Pedidos | http://localhost:8083/pedidos |

---

## Endpoints

### Clientes (porta 8081)

| Método | Rota | Descrição |
|---|---|---|
| GET | /clientes | Lista todos os clientes |
| GET | /clientes/:id | Busca cliente por ID |
| POST | /clientes | Cria um novo cliente |
| PUT | /clientes/:id | Atualiza um cliente |
| DELETE | /clientes/:id | Remove um cliente |

**Exemplo de criação:**
```json
POST http://localhost:8081/clientes
{
    "nome": "João Pedro",
    "email": "joao@email.com",
    "telefone": "49999999999",
    "endereco": "Rua das Flores, 123 - Ibirama/SC"
}
```

### Produtos (porta 8082)

| Método | Rota | Descrição |
|---|---|---|
| GET | /produtos | Lista todos os produtos |
| GET | /produtos/:id | Busca produto por ID |
| POST | /produtos | Cria um novo produto |
| PUT | /produtos/:id | Atualiza um produto |
| DELETE | /produtos/:id | Remove um produto |

**Exemplo de criação:**
```json
POST http://localhost:8082/produtos
{
    "nome": "Notebook Dell",
    "descricao": "Notebook Dell Inspiron 15 polegadas",
    "preco": 3500.00,
    "estoque": 10,
    "categoria": "Informatica"
}
```

### Pedidos (porta 8083)

| Método | Rota | Descrição |
|---|---|---|
| GET | /pedidos | Lista todos os pedidos |
| GET | /pedidos/:id | Busca pedido por ID |
| POST | /pedidos | Cria um novo pedido |
| PUT | /pedidos/:id | Atualiza um pedido |
| DELETE | /pedidos/:id | Remove um pedido |

**Exemplo de criação:**
```json
POST http://localhost:8083/pedidos
{
    "clienteId": 1,
    "total": 3500.00,
    "enderecoEntrega": "Rua das Flores, 123 - Ibirama/SC",
    "itens": [
        {
            "produtoId": 1,
            "quantidade": 1,
            "precoUnitario": 3500.00
        }
    ]
}
```

---

## Estrutura do projeto

ecommerce/
├── docker-compose.yml
├── servico-clientes/          # Go
│   ├── Dockerfile
│   ├── main.go
│   ├── controllers/
│   ├── models/
│   └── database/
├── servico-produtos/          # Go
│   ├── Dockerfile
│   ├── main.go
│   ├── controllers/
│   ├── models/
│   └── database/
└── servico-pedidos/           # Java Spring Boot
└── servico-pedidos/
├── dockerfile
├── pom.xml
└── src/
└── main/java/com/ecommerce/servico_pedidos/
├── Model/
├── controller/
└── repository/

---

## Banco de dados

O PostgreSQL é iniciado automaticamente via Docker com as seguintes configurações:

| Configuração | Valor |
|---|---|
| Host | localhost |
| Porta | 5432 |
| Banco | ecommerce |
| Usuário | postgres |
| Senha | admin123 |

As tabelas são criadas automaticamente na primeira execução.

---

## Desenvolvido por

João Pedro Parro — UDESC Ibirama — Arquitetura de Software 2026

