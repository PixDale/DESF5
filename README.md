# Desafio Final - Bootcamp: Arquiteto(a) de Software
Nome: Felipe Galdino dos Santos

---

## Sumário

1. [Diagrama de Arquitetura (C4 Model)](#1-diagrama-de-arquitetura-c4-model)
2. [Estrutura de Pastas MVC / Clean Architecture](#2-estrutura-de-pastas-mvc--clean-architecture)
3. [Explicação da Estrutura e Componentes](#3-explicação-da-estrutura-e-componentes)
4. [Código Funcionando](#4-código-funcionando)
5. [Persistência Funcionando](#5-persistência-funcionando)
6. [Clean Architecture, SOLID e Design Patterns](#6-clean-architecture-solid-e-design-patterns)
7. [Referências Bibliográficas](#7-referências-bibliográficas)

---

## 1. Diagrama de Arquitetura (C4 Model)

A API possui três domínios (Cliente, Produto, Pedido), porém os diagramas de Nível 3 e Nível 4 focam no componente **Pedido** para manter a representação mais concisa. Pedido é o domínio mais rico, pois realiza orquestração cross-domain (valida existência de Cliente e Produto, faz snapshot de preço e usa transações).

### Nível 1 - Contexto do Sistema

![Nível 1 - Contexto](docs/images/nivel1-contexto.png)

O Usuário (via Insomnia/Postman) envia requisições HTTP/JSON para a DESF5 REST API na porta 8080. A API é o único sistema - não há integrações externas.

### Nível 2 - Contêineres

![Nível 2 - Contêineres](docs/images/nivel2-containers.png)

Dois contêineres compõem o sistema: a **Go API Application** (binário Go que expõe 21 endpoints REST usando chi v5) e o **SQLite Database** (arquivo `desf5.db` embarcado no mesmo processo via driver pure-Go `modernc.org/sqlite`, sem servidor externo).

### Nível 3 - Componentes (Clean Architecture - Pedido)

![Nível 3 - Componentes](docs/images/nivel3-componentes.png)

Dentro da Go API Application, o fluxo do Pedido passa por 7 componentes organizados em Clean Architecture: **Router (chi)** roteia para **PedidoController**, que usa **PedidoDTO** para converter JSON e delega para **PedidoUseCase**. O use case depende de **Repository Interfaces** (portas) e usa **Entities** para validação. **PedidoSQLite** implementa a interface e acessa o banco com transações. As dependências apontam sempre para dentro - o Domain Layer não importa nenhum outro pacote.

### Nível 4 - Código (Domain Layer)

![Nível 4 - Código](docs/images/nivel4-codigo.png)

O Domain Layer contém 4 structs de entidade (Cliente, Produto, Pedido, PedidoItem) com campos tipados e métodos `Validate()` e `CalcularTotal()`, erros sentinela (`ErrNotFound`, `ErrValidation`) com tipo `ValidationError`, 3 interfaces de repositório com 7 métodos cada, e 3 implementações SQLite com verificação em tempo de compilação (`var _ Repository = (*Impl)(nil)`). Pedido referencia Cliente (N:1) e contém PedidoItem (1:N), que referencia Produto (N:1).

---

## 2. Estrutura de Pastas MVC / Clean Architecture

```
DESF5/
├── cmd/
│   └── api/
│       └── main.go                          # Entry point - Factory/DI wiring
├── internal/
│   ├── domain/                              # DOMAIN LAYER (camada mais interna)
│   │   ├── entity/
│   │   │   ├── cliente.go                   # Entidade Cliente + Validate()
│   │   │   ├── produto.go                   # Entidade Produto + Validate()
│   │   │   ├── pedido.go                    # Entidade Pedido + PedidoItem + CalcularTotal()
│   │   │   └── errors.go                    # Erros de domínio (ErrNotFound, ErrValidation)
│   │   └── repository/                      # Interfaces dos repositórios (portas)
│   │       ├── cliente_repository.go
│   │       ├── produto_repository.go
│   │       └── pedido_repository.go
│   ├── usecase/                             # USE CASE LAYER (lógica de negócio)
│   │   ├── cliente_usecase.go
│   │   ├── produto_usecase.go
│   │   └── pedido_usecase.go                # Orquestração cross-domain
│   ├── adapter/                             # ADAPTER LAYER
│   │   ├── controller/                      # Controllers (MVC "Controller")
│   │   │   ├── cliente_controller.go
│   │   │   ├── produto_controller.go
│   │   │   ├── pedido_controller.go
│   │   │   └── response.go                  # Helpers de resposta JSON
│   │   ├── dto/                             # DTOs (MVC "View" - representação JSON)
│   │   │   ├── cliente_dto.go
│   │   │   ├── produto_dto.go
│   │   │   └── pedido_dto.go
│   │   └── repository/                      # Implementações dos repositórios (adaptadores)
│   │       ├── cliente_sqlite.go
│   │       ├── produto_sqlite.go
│   │       └── pedido_sqlite.go
│   └── infra/                               # INFRASTRUCTURE LAYER
│       └── db/
│           └── sqlite.go                    # Conexão SQLite + criação de tabelas
├── docs/
│   └── insomnia_collection.json             # Coleção Insomnia (21 endpoints)
├── go.mod
├── go.sum
└── README.md                                # Este documento
```

### Mapeamento MVC ↔ Clean Architecture

| MVC         | Clean Architecture    | Pacote Go                          |
|-------------|----------------------|------------------------------------|
| **Model**   | Domain Entity         | `internal/domain/entity/`          |
| **View**    | DTO (JSON responses)  | `internal/adapter/dto/`            |
| **Controller** | Controller + UseCase | `internal/adapter/controller/` + `internal/usecase/` |

A arquitetura adotada usa **Clean Architecture** como organização estrutural macro, com **MVC** atuando no nível da camada de apresentação (Adapter Layer). O Model corresponde às entidades de domínio, o View corresponde aos DTOs que serializam as respostas JSON, e o Controller recebe as requisições HTTP e delega à camada de Use Case.

---

## 3. Explicação da Estrutura e Componentes

### 3.1 Domain Layer (`internal/domain/`)

A camada mais interna. Não possui nenhuma dependência externa, contém apenas a lógica de negócio pura.

**Entidades (`entity/`):**

- **`Cliente`** - campos: ID (int64), Nome (string), Email (string), Telefone (string). Possui método `Validate()` que verifica se nome e email estão preenchidos.
- **`Produto`** - campos: ID (int64), Nome (string), Descricao (string), Preco (float64). Validação: nome obrigatório e preço > 0.
- **`Pedido`** - campos: ID, ClienteID, Data (time.Time), Status (string), Total (float64), Itens ([]PedidoItem). Validação: clienteID > 0, ao menos um item, cada item com produtoID e quantidade > 0. Método `CalcularTotal()` calcula automaticamente o total somando `PrecoUnitario × Quantidade` de cada item.
- **`PedidoItem`** - campos: ID, PedidoID, ProdutoID, Quantidade (int), PrecoUnitario (float64).
- **`errors.go`** - define erros sentinela `ErrNotFound` e `ErrValidation`, além do tipo `ValidationError` com campo e mensagem.

**Interfaces dos Repositórios (`repository/`):**

Cada interface define 7 operações: `Create`, `FindAll`, `FindByID`, `FindByNome`, `Update`, `Delete`, `Count`. Estas são **portas** (ports); definem O QUE a persistência deve fazer, sem determinar COMO.

```go
type ClienteRepository interface {
    Create(cliente *entity.Cliente) (*entity.Cliente, error)
    FindAll() ([]entity.Cliente, error)
    FindByID(id int64) (*entity.Cliente, error)
    FindByNome(nome string) ([]entity.Cliente, error)
    Update(cliente *entity.Cliente) (*entity.Cliente, error)
    Delete(id int64) error
    Count() (int64, error)
}
```

### 3.2 Use Case Layer (`internal/usecase/`)

Camada de lógica de negócio / regras de aplicação. Depende **apenas** do Domain Layer.

- **`ClienteUseCase`** - recebe `ClienteRepository` (interface) via construtor. Métodos: `Criar`, `ListarTodos`, `BuscarPorID`, `BuscarPorNome`, `Atualizar`, `Deletar`, `Contar`. Valida a entidade antes de persistir. Verifica existência antes de atualizar/deletar.
- **`ProdutoUseCase`** - mesmo padrão do ClienteUseCase.
- **`PedidoUseCase`** - recebe **três** interfaces de repositório: `PedidoRepository`, `ClienteRepository`, `ProdutoRepository`. No método `Criar`: valida a entidade, verifica se o Cliente existe, verifica se cada Produto existe, faz snapshot do preço unitário do produto, define data/status, e calcula o total automaticamente. Demonstra **orquestração cross-domain**.

### 3.3 Adapter Layer (`internal/adapter/`)

Camada de adaptação entre o mundo externo (HTTP, banco de dados) e a lógica de negócio.

**Controllers (`controller/`):**

Cada controller registra rotas HTTP via `chi.Router` e traduz requisições HTTP em chamadas ao Use Case:

| Método | Rota                        | Descrição              |
|--------|-----------------------------|------------------------|
| POST   | `/api/v1/clientes`          | Criar cliente          |
| GET    | `/api/v1/clientes`          | Listar todos           |
| GET    | `/api/v1/clientes/{id}`     | Buscar por ID          |
| GET    | `/api/v1/clientes/search?nome=X` | Buscar por nome   |
| GET    | `/api/v1/clientes/count`    | Contar                 |
| PUT    | `/api/v1/clientes/{id}`     | Atualizar              |
| DELETE | `/api/v1/clientes/{id}`     | Deletar                |
| POST   | `/api/v1/produtos`          | Criar produto          |
| GET    | `/api/v1/produtos`          | Listar todos           |
| GET    | `/api/v1/produtos/{id}`     | Buscar por ID          |
| GET    | `/api/v1/produtos/search?nome=X` | Buscar por nome   |
| GET    | `/api/v1/produtos/count`    | Contar                 |
| PUT    | `/api/v1/produtos/{id}`     | Atualizar              |
| DELETE | `/api/v1/produtos/{id}`     | Deletar                |
| POST   | `/api/v1/pedidos`           | Criar pedido (c/ itens)|
| GET    | `/api/v1/pedidos`           | Listar todos (c/ itens)|
| GET    | `/api/v1/pedidos/{id}`      | Buscar por ID          |
| GET    | `/api/v1/pedidos/search?nome=X` | Buscar por nome do cliente |
| GET    | `/api/v1/pedidos/count`     | Contar                 |
| PATCH  | `/api/v1/pedidos/{id}/status` | Atualizar status     |
| DELETE | `/api/v1/pedidos/{id}`      | Deletar (cascata)      |

**Total: 21 endpoints.**

**DTOs (`dto/`):**

Structs separadas das entidades, dedicadas à serialização/desserialização JSON. Cada domínio possui:
- `CreateXxxRequest` - dados de entrada para criação
- `UpdateXxxRequest` - dados de entrada para atualização
- `XxxResponse` - dados de saída
- Funções mapeadoras: `ToEntity()` (Request → Entity), `FromEntity()` (Entity → Response)

**Implementações de Repositório (`repository/`):**

- `ClienteSQLite`, `ProdutoSQLite`, `PedidoSQLite` - implementam as interfaces definidas no Domain, usando SQL puro com `database/sql`.
- Cada implementação possui verificação de interface em tempo de compilação: `var _ repository.ClienteRepository = (*ClienteSQLite)(nil)`
- `PedidoSQLite` usa **transações** no `Create` (insere pedido + itens atomicamente) e no `Delete` (remove itens + pedido).
- `FindByNome` do Pedido faz JOIN com a tabela de clientes para buscar pedidos pelo nome do cliente.

### 3.4 Infrastructure Layer (`internal/infra/` + `cmd/`)

**`infra/db/sqlite.go`** - função `NewSQLiteDB()` que:
1. Abre a conexão com SQLite (driver puro Go, sem CGo)
2. Habilita `PRAGMA journal_mode=WAL` (melhor performance concorrente)
3. Habilita `PRAGMA foreign_keys=ON` (integridade referencial)
4. Cria as 4 tabelas: `clientes`, `produtos`, `pedidos`, `pedido_itens`

**`cmd/api/main.go`** - ponto de entrada que atua como **Composition Root** (Factory Pattern):
1. Cria a conexão com o banco
2. Instancia os repositórios concretos (SQLite)
3. Injeta nos Use Cases (DI via construtor)
4. Injeta nos Controllers
5. Monta as rotas no router chi
6. Inicia o servidor HTTP na porta 8080

```go
// Factory Pattern, main.go é o único ponto que conhece tipos concretos
clienteRepo := adapterRepo.NewClienteSQLite(database)
produtoRepo := adapterRepo.NewProdutoSQLite(database)
pedidoRepo  := adapterRepo.NewPedidoSQLite(database)

clienteUC := usecase.NewClienteUseCase(clienteRepo)
produtoUC := usecase.NewProdutoUseCase(produtoRepo)
pedidoUC  := usecase.NewPedidoUseCase(pedidoRepo, clienteRepo, produtoRepo)
```

---

## 4. Código Funcionando

### Tecnologias Utilizadas

| Tecnologia | Versão | Propósito |
|------------|--------|-----------|
| Go (Golang) | 1.25 | Linguagem principal |
| chi (go-chi/chi/v5) | 5.2.5 | Router HTTP leve, compatível com stdlib |
| modernc.org/sqlite | 1.48.0 | Driver SQLite puro Go (sem CGo) |

### Como Executar

```bash
# Clonar e entrar no diretório
cd DESF5

# Baixar dependências
go mod download

# Compilar
go build ./...

# Executar
go run cmd/api/main.go
```

O servidor inicia em `http://localhost:8080`. O banco de dados `desf5.db` é criado automaticamente no diretório do projeto.

### Exemplos de Requisição (PowerShell)

**Criar Cliente:**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/clientes" -Method POST `
  -ContentType "application/json" `
  -Body '{"nome":"João Silva","email":"joao@email.com","telefone":"11999998888"}'
```

**Criar Produto:**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/produtos" -Method POST `
  -ContentType "application/json" `
  -Body '{"nome":"Notebook Dell","descricao":"Inspiron 15pol","preco":3500.00}'
```

**Criar Pedido (com itens):**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/pedidos" -Method POST `
  -ContentType "application/json" `
  -Body '{"cliente_id":1,"itens":[{"produto_id":1,"quantidade":2}]}'
```

Resposta esperada:
```json
{
  "id": 1,
  "cliente_id": 1,
  "data": "2026-03-28T23:18:06-03:00",
  "status": "pendente",
  "total": 7000,
  "itens": [
    {
      "id": 1,
      "produto_id": 1,
      "quantidade": 2,
      "preco_unitario": 3500
    }
  ]
}
```

Nota: o preço unitário é capturado automaticamente do cadastro do produto (snapshot), e o total é calculado automaticamente (2 × 3500 = 7000).

Uma coleção Insomnia com todos os 21 endpoints está disponível em [`docs/insomnia_collection.json`](docs/insomnia_collection.json), pronta para importação.

---

## 5. Persistência Funcionando

### Banco de Dados: SQLite

O SQLite foi escolhido por ser um banco embarcado, sem necessidade de servidor externo, com armazenamento em arquivo único (`desf5.db`).

O driver utilizado (`modernc.org/sqlite`) é uma implementação **100% puro Go**, não requer compilador C (CGo), facilitando a compilação em Windows.

### Schema do Banco

```sql
CREATE TABLE IF NOT EXISTS clientes (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    nome      TEXT NOT NULL,
    email     TEXT NOT NULL,
    telefone  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS produtos (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    nome      TEXT NOT NULL,
    descricao TEXT NOT NULL DEFAULT '',
    preco     REAL NOT NULL
);

CREATE TABLE IF NOT EXISTS pedidos (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    cliente_id INTEGER NOT NULL,
    data       TEXT    NOT NULL,
    status     TEXT    NOT NULL DEFAULT 'PENDENTE',
    total      REAL    NOT NULL DEFAULT 0,
    FOREIGN KEY (cliente_id) REFERENCES clientes(id)
);

CREATE TABLE IF NOT EXISTS pedido_itens (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    pedido_id      INTEGER NOT NULL,
    produto_id     INTEGER NOT NULL,
    quantidade     INTEGER NOT NULL,
    preco_unitario REAL    NOT NULL,
    FOREIGN KEY (pedido_id)  REFERENCES pedidos(id)  ON DELETE CASCADE,
    FOREIGN KEY (produto_id) REFERENCES produtos(id)
);
```

**Integridade referencial:** Foreign Keys habilitadas via `PRAGMA foreign_keys=ON`. A tabela `pedido_itens` referencia tanto `pedidos` quanto `produtos`. Delete CASCADE garante que ao deletar um pedido, seus itens são removidos.

**PRAGMAs configurados:**
- `journal_mode=WAL` - Write-Ahead Logging para melhor performance concorrente
- `foreign_keys=ON` - Ativa verificação de chaves estrangeiras

---

## 6. Clean Architecture, SOLID e Design Patterns

### 6.1 Clean Architecture

A aplicação segue a **Clean Architecture** proposta por Robert C. Martin (Uncle Bob), organizada em 4 camadas concêntricas:

| Camada | Diretório | Responsabilidade | Depende de |
|--------|-----------|------------------|------------|
| Domain | `internal/domain/` | Entidades, regras de negócio, interfaces | Nada |
| Use Case | `internal/usecase/` | Lógica de aplicação, orquestração | Domain |
| Adapter | `internal/adapter/` | Controllers, DTOs, repo impls | Domain, Use Case |
| Infrastructure | `cmd/api/`, `internal/infra/` | Framework, DB, wiring | Todas |

**Regra de Dependência:** as camadas internas nunca importam as externas. O pacote `domain/` não faz `import` de nenhum outro pacote do projeto. O `usecase/` importa apenas `domain/`. Isto é verificável inspecionando os imports de cada arquivo.

### 6.2 Princípios SOLID

| Princípio | Aplicação no Projeto |
|-----------|---------------------|
| **S** - Single Responsibility | Cada pacote Go tem uma responsabilidade única: `entity/` contém apenas entidades, `usecase/` apenas lógica de negócio, `controller/` apenas handlers HTTP, `repository/` apenas acesso a dados. Em Go, pacotes são a unidade natural de SRP. |
| **O** - Open/Closed | As entidades podem ser estendidas via composição (struct embedding) sem modificação. Novas funcionalidades podem ser adicionadas criando novos use cases que compõem os existentes. |
| **L** - Liskov Substitution | Em Go, interfaces são satisfeitas **implicitamente**. Qualquer struct que implemente os métodos de `ClienteRepository` pode ser substituída (ex: trocar `ClienteSQLite` por uma implementação em memória para testes) sem alterar nenhum código consumidor. |
| **I** - Interface Segregation | Seguimos o princípio "Accept interfaces, return structs" (Jack Lindamood). Cada interface de repositório define apenas os métodos necessários (7 métodos CRUD). Os construtores retornam tipos concretos, mas aceitam interfaces. |
| **D** - Dependency Inversion | Os Use Cases dependem de **interfaces** (`repository.ClienteRepository`), não de implementações concretas (`ClienteSQLite`). A inversão é realizada no `main.go`, que injeta as implementações concretas via construtor. O Domain Layer define as abstrações; o Adapter Layer fornece as implementações. |

**Verificação em tempo de compilação:**
```go
// Garante que ClienteSQLite implementa ClienteRepository em tempo de compilação
var _ repository.ClienteRepository = (*ClienteSQLite)(nil)
```

### 6.3 Design Patterns

| Padrão | Aplicação no Projeto |
|--------|---------------------|
| **Repository Pattern** | Interfaces `ClienteRepository`, `ProdutoRepository`, `PedidoRepository` abstraem o acesso a dados. Definidas no Domain Layer (port), implementadas no Adapter Layer (adapter). Permite trocar a tecnologia de persistência sem alterar a lógica de negócio. |
| **DTO (Data Transfer Object)** | `CreateClienteRequest`, `ClienteResponse`, etc. Structs separadas das entidades de domínio, dedicadas exclusivamente à transferência de dados via HTTP/JSON. Funções mapeadoras `ToEntity()` e `FromEntity()` realizam a conversão. |
| **Dependency Injection (Constructor Injection)** | Todas as dependências são explícitas e injetadas via construtores `NewXxx()`. Exemplo: `NewClienteUseCase(repo repository.ClienteRepository)`. Não utiliza frameworks de DI - segue a prática idiomática Go de injeção pura via construtor. |
| **Factory Pattern** | `main.go` atua como **Composition Root** / Factory - é o único ponto que instancia todos os tipos concretos e monta o grafo de dependências completo: DB → Repos → UseCases → Controllers → Router → Server. |
| **Strategy Pattern** | As interfaces de repositório permitem trocar a **estratégia** de persistência. A implementação SQLite pode ser substituída por PostgreSQL, MongoDB ou in-memory sem alterar nenhum Use Case ou Controller. A estratégia é selecionada no `main.go`. |

### 6.4 Idiomas Go Aplicados

- **Interfaces implícitas** - Go não tem `implements`; a satisfação é verificada pelo compilador automaticamente
- **"Accept interfaces, return structs"** - construtores retornam `*ClienteSQLite`, funções aceitam `repository.ClienteRepository`
- **Sem framework de DI** - injeção pura via construtor, composta no `main.go`
- **Sem diretório `/src`** - convenção Go oficial (go.dev/doc/modules/layout)
- **Diretório `internal/`** - impede importação por projetos externos (enforced pelo compilador Go)
- **Construtores `NewXxx()`** - padrão Go para criação de structs, validando dependências obrigatórias
- **Retorno `(result, error)`** - tratamento de erros explícito, sem exceções/panic para erros esperados

---

## 7. Referências Bibliográficas

1. MARTIN, Robert C. **"The Clean Architecture"**. The Clean Code Blog, 2012. Disponível em: https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html

2. CHENEY, Dave. **"SOLID Go Design"**. GolangUK Keynote, 2016. Disponível em: https://dave.cheney.net/2016/08/20/solid-go-design

3. LINDAMOOD, Jack. **"Preemptive Interface Anti-Pattern in Go"**. Princípio "Accept interfaces, return structs".

4. Go Team. **"Organizing a Go module"**. go.dev Documentation. Disponível em: https://go.dev/doc/modules/layout

5. Go Team. **"Effective Go"**. go.dev Documentation. Disponível em: https://go.dev/doc/effective_go

6. SETIAWAN, Iman Tumorang (bxcodec). **"go-clean-arch"**. Implementação de referência Clean Architecture em Go. Disponível em: https://github.com/bxcodec/go-clean-arch

7. Three Dots Labs. **"Clean Architecture in Go"**. threedots.tech. Disponível em: https://threedots.tech/post/introducing-clean-architecture/

8. Refactoring Guru. **"Design Patterns in Go"**. Disponível em: https://refactoring.guru/design-patterns/go
