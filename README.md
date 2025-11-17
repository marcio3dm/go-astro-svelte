# Demo: Arquitetura Híbrida Go + Astro (Ilhas)

Este projeto é uma demonstração técnica que ilustra os benefícios da
Arquitetura de Ilhas do Astro (servindo HTML estático - SSG) em
comparação com uma abordagem SSR (Server-Side Rendering) tradicional.

O objetivo é provar como uma aplicação frontend moderna (Astro) pode ser
perfeitamente integrada a um backend monolítico existente (Go), obtendo
performance máxima (0-KB JS por padrão) sem sacrificar a interatividade.

Nesta arquitetura, o servidor Go atua como o único "monolítico", sendo
responsável por servir não apenas as APIs (REST e WebSocket), mas também
os arquivos estáticos (HTML/CSS/JS) gerados pelo build do Astro.

------------------------------------------------------------------------

## 🚀 Conceito Central

A demonstração simula um cenário corporativo comum: uma empresa possui
um backend Go robusto e quer um frontend web rápido.

### Abordagem SSR (Ex: Next.js)

Exigiria acoplar o frontend a um servidor Node.js, criando dois
"backends" para gerenciar, ou forçar o Go a rodar JavaScript (o que é
complexo).

### Abordagem SPA (Ex: React/Svelte puros)

Enviaria um grande bundle de JS para o cliente, resultando em um
Time-to-Interactive (TTI) lento, mesmo para páginas com conteúdo
majoritariamente estático.

### Abordagem de Ilhas (Este Projeto)

O Astro gera **90% da página como HTML estático (SSG)**.\
Apenas os componentes interativos (como o chat e o teste de carga) são
"hidratados" no cliente.\
O Go simplesmente serve esses arquivos estáticos, mantendo a arquitetura
simples e ultra-performática.

------------------------------------------------------------------------

## 🛠️ Stack de Tecnologia

### Backend (`backend/`)

-   **Go (Golang)**: O servidor monolítico.
-   **gorilla/websocket**: Para comunicação em tempo real.
-   **net/http**: Para servir APIs REST e os arquivos estáticos do
    frontend.

### Frontend (`frontend/`)

-   **Astro**: Framework baseado em Arquitetura de Ilhas.
-   **Svelte**: Usado para as ilhas interativas (`.svelte`).
-   **TailwindCSS**: Estilização rápida.

------------------------------------------------------------------------

## 📁 Estrutura do Projeto

    /
    ├── backend/        # O servidor monolítico Go
    │   ├── main.go        # Ponto de entrada, rotas (API, WS, Estáticos)
    │   ├── hub/           # Lógica do Hub WebSocket
    │   └── handlers/      # Lógica do Handler WebSocket
    │
    └── frontend/          # Projeto Astro + Svelte
        ├── src/
        │   ├── components/ # Ilhas (StaticCard.astro, LiveStatus.svelte, etc.)
        │   ├── layouts/    # Layout principal
        │   ├── pages/      # Página principal (index.astro)
        │   └── store.js    # Svelte Store para comunicação entre ilhas
        ├── astro.config.mjs
        └── tailwind.config.mjs

------------------------------------------------------------------------

## ⚡ Como Executar

### 1. Backend (Go)

``` bash
cd backend
go mod tidy
go run .
```

Servidor: **http://localhost:8080**

------------------------------------------------------------------------

### 2. Frontend (Astro)

``` bash
cd frontend
npm install
npm run build
```

O build gera `frontend/dist`, servido automaticamente pelo Go.

------------------------------------------------------------------------

### 3. Ver a Demo

Acesse:

**http://localhost:8080**

(Não use a porta de desenvolvimento do Astro.)

------------------------------------------------------------------------

## ✨ Funcionalidades da Demonstração

### 🧊 Ilha Morta (0-KB JS)

O `StaticCard.astro` é HTML + CSS puro --- nenhum JS enviado.

### ⚡ Ilhas Interativas (Svelte)

`LiveStatus.svelte` e `LargeList.svelte` são hidratados e tornam-se
micro-SPAs independentes.

### 🔌 Comunicação Go → Svelte (WebSocket)

-   A ilha `LiveStatus` conecta-se a `/ws`.
-   Recebe atualizações do backend a cada 2s.
-   O chat de broadcast também usa esse WebSocket.

### 🔄 Comunicação Svelte → Go (REST)

A ilha `LargeList` chama:

    /api/large-list?size=...

Para realizar testes de carga.

### 🔗 Comunicação Ilha → Ilha (Svelte Store)

A ilha 2 envia resultados para `store.js`.\
A ilha 1 lê e exibe estes dados como "Log do Teste de Performance".