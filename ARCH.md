# Arquitetura — hotel-reservation-go-api

Layout alinhado ao piloto [books-go-api/ARCH.md](../books-go-api/ARCH.md) e ao guia [go-test-example/ARCH.md](../go-test-example/ARCH.md).

| Camada | Pacote | Responsabilidade |
|--------|--------|------------------|
| Domain | `internal/domain` | Entidades e regras puras (sem HTTP/SQL) |
| Ports | `internal/ports` | Interfaces consumidas pelos casos de uso |
| Application | `internal/application` | Casos de uso, DTOs e lógica de datas de reserva |
| Infrastructure | `internal/infrastructure/...` | SQLite, HTTP, JWT, ViaCEP |
| Composição | `internal/app/wire.go`, `cmd/api/main.go` | Montagem de dependências |

Fluxo de dependência: handlers → application → ports + domain; adapters de infraestrutura implementam `ports`.