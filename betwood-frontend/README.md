# Betwood Frontend - React + TypeScript

Frontend moderno para a aplicação de arbitragem esportiva Betwood, construído com React, TypeScript e Vite.

## 🚀 Tecnologias

- **React 18** - Biblioteca UI
- **TypeScript** - Tipagem estática
- **Vite** - Build tool ultra-rápida
- **CSS3** - Estilização customizada com tema Robin Hood

## 📁 Estrutura

```
src/
├── api.ts          # Cliente API para comunicação com backend Go
├── App.tsx         # Componente principal
├── App.css         # Estilos da aplicação
├── index.css       # Estilos globais
├── main.tsx        # Entry point
└── types.ts        # Tipos TypeScript compartilhados
```

## 🛠️ Instalação

```bash
npm install
```

## 🏃 Desenvolvimento

```bash
npm run dev
```

Acessar em `http://localhost:3000`

O Vite está configurado com proxy para `/api/v1` → `http://localhost:8080/api/v1`

## 📦 Build

```bash
npm run build
```

Os arquivos de produção serão gerados na pasta `dist/`

## 🔗 Integração com Backend

O frontend se comunica com o backend Go através dos seguintes endpoints:

- `GET /api/v1/arbitrages` - Lista oportunidades de arbitragem
- `POST /api/v1/arbitrages/calculate` - Calcula distribuição ótima de stakes

### Configuração do Proxy

O `vite.config.ts` já está configurado para fazer proxy das requisições API:

```typescript
server: {
  port: 3000,
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
    },
  },
}
```

## 🎨 Tema

Design premium inspirado em Robin Hood:
- Cores: Verde floresta (#1a472a) e Dourado (#d4af37)
- Interface responsiva (desktop e mobile)
- Cards com efeito glassmorphism

## 📝 Mock Data

Quando o backend não está disponível, o frontend usa dados mockados para desenvolvimento e demonstração.

## 🔄 Próximos Passos

1. Implementar calculadora personalizada com travamento de stakes
2. Adicionar histórico de apostas
3. Integrar sistema de gamificação (níveis, XP, ranking)
4. Adicionar autenticação de usuários
5. Implementar atualizações em tempo real via WebSocket
