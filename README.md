# Todo List CLI

Um aplicativo de linha de comando (CLI) simples e rápido para gerenciar tarefas, construído em Go, permitindo que os usuários criem, listem, marquem como concluídas e removam tarefas diretamente do terminal.

---

## Funcionalidades

- Adicionar tarefas
- Listar todas as tarefas
- Marcar tarefas como concluídas
- Remover tarefas
- Armazenamento em arquivo JSON
- Suporte a MockStore para testes unitários

---

## Tecnologias

- Go
- [urfave/cli](https://github.com/urfave/cli) para criação do CLI
- JSON para armazenamento de dados
- Testes unitários com Go `testing` e MockStore

---

## Estrutura do Projeto

```
todolist/
├── cmd/
│   └── app.go                # Inicialização do CLI
├── internal/
│   ├── task/
│   │   ├── model.go          # Estrutura da Task
│   │   ├── service.go        # Lógica de negócio
│   │   └── service_test.go   # Testes unitários
│   └── store/
│       ├── json_store.go     # Implementação de armazenamento em JSON
│       └── mock_store.go     # MockStore para testes
├── data/
│   └── tasks.json            # Armazenamento de tarefas
├── main.go
├── go.mod
└── README.md
```

---

## Instalação

1. Clone o repositório:

```bash
git clone https://github.com/seu-usuario/todolist.git
cd todolist
```

2. Baixe as dependências:

```bash
go mod tidy
```

3. Execute o CLI:

```bash
go run cmd/app.go add "Minha primeira tarefa"
go run cmd/app.go list
```

---

## Comandos

- `add <tarefa>`: Adiciona uma nova tarefa
- `list`: Lista todas as tarefas
- `done <ID>`: Marca a tarefa com o ID fornecido como concluída
- `remove <ID>`: Remove a tarefa com o ID fornecido

---

## Testes

Para executar os testes unitários:

```bash
go test ./internal/task -v
```

O projeto usa a MockStore para testar a lógica de negócio sem precisar manipular arquivos JSON reais.

---

## Exemplo de Uso

```bash
# Adicionar tarefa
go run cmd/app.go add "Estudar Go"

# Listar tarefas
go run cmd/app.go list

# Marcar tarefa como concluída
go run cmd/app.go done 1

# Remover tarefa
go run cmd/app.go remove 1
```