# Betwood Backend - Go

Backend em Go para o sistema de arbitragem esportiva Betwood.

## 🏹 Visão Geral

API RESTful desenvolvida em **Go (Golang)** focada em:
- Detecção de oportunidades de arbitragem esportiva
- Cálculo inteligente de stakes (valores de aposta)
- Alta performance e segurança
- Baixa latência para dados em tempo real

## 🚀 Funcionalidades

### Principais Endpoints

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| `GET` | `/api/v1/arbitrages` | Lista todas as oportunidades de arbitragem detectadas |
| `POST` | `/api/v1/arbitrages/calculate` | Calcula distribuição ideal de apostas |
| `GET` | `/api/v1/health` | Health check da API |

### Recursos Implementados

✅ **Detecção Automática de Arbitragem**
- Analisa odds de múltiplas casas simultaneamente
- Identifica oportunidades com lucro garantido
- Ordena por percentual de lucro

✅ **Calculadora Inteligente**
- Distribui stakes proporcionalmente para maximizar retorno
- Suporte a travamento de valores em casas específicas
- Arredondamento de stakes para disfarçar padrões
- Cálculo de ROI e lucro garantido

✅ **Casas de Apostas Integradas**
- Betano, KTO, Bet365, Pinnacle, Betfair
- 1xBet, Sportingbet, Bwin, Betway

## 📁 Estrutura do Projeto

```
betwood-go/
├── cmd/
│   └── main.go              # Entry point da aplicação
├── internal/
│   ├── handlers/            # HTTP handlers
│   │   └── arbitrage_handler.go
│   ├── models/              # Modelos de dados
│   │   └── models.go
│   ├── services/            # Regras de negócio
│   └── repositories/        # Acesso a dados
├── pkg/
│   ├── arbitrage/           # Lógica core de arbitragem
│   │   └── service.go
│   └── utils/               # Utilitários
├── configs/                 # Configurações
├── go.mod                   # Dependências Go
└── README.md
```

## 🛠️ Tecnologias

- **Linguagem**: Go 1.19+
- **Router**: Gorilla Mux
- **Arquitetura**: Clean Architecture
- **Segurança**: Tipagem estática, memória segura, sem garbage collection surprises

## 🏃 Como Rodar

### Pré-requisitos
- Go 1.19 ou superior
- Git

### Instalação

```bash
# Clone o repositório
cd /workspace/betwood-go

# Instale dependências
go mod tidy

# Build
go build -o betwood ./cmd/main.go

# Executar
./betwood
```

O servidor iniciará na porta `8080` (configurável via variável de ambiente `PORT`).

### Testando a API

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Listar arbitragens
curl http://localhost:8080/api/v1/arbitrages

# Calcular stakes
curl -X POST http://localhost:8080/api/v1/arbitrages/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "total_invest": 500,
    "odds": [
      {"bookmaker_id": "betano", "outcome": "home", "value": 2.10},
      {"bookmaker_id": "pinnacle", "outcome": "draw", "value": 3.60},
      {"bookmaker_id": "pinnacle", "outcome": "away", "value": 4.20}
    ],
    "round_stakes": true
  }'
```

## 📊 Exemplo de Resposta

### GET /api/v1/arbitrages

```json
[
  {
    "id": "arb_123456",
    "event": {
      "sport": "Futebol",
      "league": "Premier League",
      "home_team": "Manchester City",
      "away_team": "Liverpool"
    },
    "profit_percent": 0.8,
    "total_invest": 100,
    "guaranteed_profit": 0.8,
    "bets": [
      {
        "bookmaker_name": "Betano",
        "outcome": "home",
        "odd_value": 2.1,
        "stake": 48,
        "return": 100.8
      },
      {
        "bookmaker_name": "Pinnacle",
        "outcome": "draw",
        "odd_value": 3.6,
        "stake": 28,
        "return": 100.8
      }
    ]
  }
]
```

## 🔒 Por que Go?

### Segurança
- **Tipagem estática forte**: Erros detectados em compile-time
- **Gerenciamento de memória seguro**: Sem buffer overflows comuns
- **Binário estático**: Menor superfície de ataque, sem dependências externas
- **Concorrência segura**: Channels e goroutines com race detection

### Performance
- **Compilado**: Execução nativa, sem overhead de interpretador
- **Concorrência nativa**: Milhares de conexões simultâneas
- **Baixa latência**: Ideal para odds em tempo real
- **Memory efficient**: Controle fino sobre alocação

### Produtividade
- **Sintaxe simples**: Curva de aprendizado rápida
- **Ferramentas embutidas**: Formatter, linter, tester
- **Ecossistema maduro**: Bibliotecas robustas para HTTP, JSON, crypto

## 🔄 Próximos Passos

- [ ] Integração com scrapers reais de odds
- [ ] Banco de dados PostgreSQL para histórico
- [ ] Autenticação JWT e autorização
- [ ] WebSocket para atualizações em tempo real
- [ ] Dockerização completa
- [ ] Deploy em produção (Kubernetes/GCP/AWS)
- [ ] Monitoramento com Prometheus + Grafana
- [ ] Rate limiting e proteção DDoS

## 📝 Licença

Projeto desenvolvido como MVP para demonstração técnica.

---

**🏹 Betwood - Sua flecha certa para lucros garantidos!**
