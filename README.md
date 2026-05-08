# Products API

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-008ECF?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![JWT](https://img.shields.io/badge/JWT-Auth-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)

API REST para gerenciamento de produtos com autenticação JWT, construída em Go seguindo Clean Architecture.

---

## Funcionalidades

- Cadastro e login de usuários com JWT
- CRUD completo de produtos (rotas protegidas)
- Senhas armazenadas com hash bcrypt
- Validação de entrada via tags do Gin
- Arquitetura em camadas: Controller → UseCase → Repository

---

## Tecnologias

| Tecnologia     | Uso                          |
|----------------|------------------------------|
| Go 1.25+       | Linguagem principal          |
| Gin            | Framework HTTP               |
| PostgreSQL 16  | Banco de dados               |
| JWT (HS256)    | Autenticação stateless       |
| bcrypt         | Hash de senhas               |
| Docker Compose | Ambiente de desenvolvimento  |
| uuid v4        | Identificadores de usuário   |

---

## Pré-requisitos

- [Go 1.21+](https://go.dev/dl/)
- [Docker e Docker Compose](https://docs.docker.com/get-docker/)

---

## Configuração

Crie um arquivo `.env` na raiz do projeto:

```env
POSTGRES_USER=go-user
POSTGRES_PASSWORD=sua_senha_segura
POSTGRES_DB=go-db
JWT_SECRET=seu_secret_jwt_longo_e_aleatorio
```

> O arquivo `.env` está listado no `.gitignore` — nunca o commite com credenciais reais.

---

## Executando com Docker

```bash
# Subir API + banco de dados
docker-compose up --build

# A API estará disponível em http://localhost:8080
```

### Schema do banco

Antes de iniciar pela primeira vez, execute o schema em `db/init.sql`:

```bash
# Via psql apontando para o container
docker exec -i go_db psql -U go-user -d go-db < db/init.sql
```

Ou monte automaticamente adicionando ao `docker-compose.yml`:

```yaml
go_db:
  volumes:
    - pgdata:/var/lib/postgresql/data
    - ./db/init.sql:/docker-entrypoint-initdb.d/init.sql  # adicionar esta linha
```

---

## Executando localmente (sem Docker)

```bash
# Instalar dependências
go mod download

# Exportar variáveis de ambiente
export POSTGRES_USER=go-user
export POSTGRES_PASSWORD=sua_senha
export POSTGRES_DB=go-db
export DB_HOST=localhost
export DB_PORT=5432
export JWT_SECRET=seu_secret

# Executar
go run cmd/main.go
```

---

## Rotas da API

### Públicas

| Método | Rota        | Descrição            |
|--------|-------------|----------------------|
| GET    | `/ping`     | Health check         |
| POST   | `/register` | Cadastrar usuário    |
| POST   | `/login`    | Login (retorna JWT)  |

### Protegidas (requer `Authorization: Bearer <token>`)

| Método | Rota               | Descrição                  |
|--------|--------------------|----------------------------|
| GET    | `/api/products`    | Listar todos os produtos   |
| GET    | `/api/product/:id` | Buscar produto por ID      |
| POST   | `/api/product`     | Criar produto              |
| PUT    | `/api/product/:id` | Atualizar produto          |
| DELETE | `/api/product/:id` | Remover produto            |

---

## Exemplos de requisição

### Registrar usuário

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"name":"João","email":"joao@example.com","password":"senha123"}'
```

**Resposta** `201 Created`:
```json
{ "message": "Usuário criado com sucesso!" }
```

### Login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"joao@example.com","password":"senha123"}'
```

**Resposta** `200 OK`:
```json
{ "token": "eyJhbGciOiJIUzI1NiIs..." }
```

### Criar produto (autenticado)

```bash
curl -X POST http://localhost:8080/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer SEU_TOKEN" \
  -d '{"name":"Notebook","price":3500.00}'
```

**Resposta** `201 Created`:
```json
{ "id_product": 1, "name": "Notebook", "price": 3500.00 }
```

---

## Testes

```bash
# Todos os testes
go test ./...

# Com saída detalhada
go test -v ./...

# Com cobertura
go test -cover ./...
```

Os testes cobrem:
- `usecase/` — lógica de negócio com repositórios mockados
- `controller/` — handlers HTTP com usecases mockados
- `middleware/` — validação e parsing de tokens JWT

---

## Estrutura do projeto

```
products-api/
├── cmd/
│   └── main.go              # Ponto de entrada e injeção de dependências
├── controller/
│   ├── auth_controller.go   # Handlers de autenticação
│   └── product_controller.go
├── db/
│   ├── conn.go              # Conexão com PostgreSQL
│   └── init.sql             # Schema do banco de dados
├── dto/
│   └── auth_dto.go          # Structs de entrada com validação
├── middleware/
│   └── auth_middleware.go   # Validação de JWT
├── model/
│   ├── product.go
│   ├── response.go
│   └── user.go
├── repository/
│   ├── auth_repository.go   # Queries de usuário
│   └── product_repository.go
├── service/
│   ├── jwt_service.go       # Geração de tokens
│   └── password_service.go  # bcrypt
├── usecase/
│   ├── auth_usecase.go      # Regra de negócio de auth
│   └── product_usecase.go
├── docker-compose.yml
├── Dockerfile
└── go.mod
```

---

## Licença

Distribuído sob a licença MIT.
