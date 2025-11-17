Demo: Arquitetura Híbrida Go + Astro (Ilhas)Este projeto é uma demonstração técnica que ilustra os benefícios da Arquitetura de Ilhas do Astro (servindo HTML estático - SSG) em comparação com uma abordagem SSR (Server-Side Rendering) tradicional.O objetivo é provar como uma aplicação frontend moderna (Astro) pode ser perfeitamente integrada a um backend monolítico existente (Go), obtendo performance máxima (0-KB JS por padrão) sem sacrificar a interatividade.Nesta arquitetura, o servidor Go atua como o único "monolítico", sendo responsável por servir não apenas as APIs (REST e WebSocket), mas também os arquivos estáticos (HTML/CSS/JS) gerados pelo build do Astro.🚀 Conceito CentralA demonstração simula um cenário corporativo comum: uma empresa possui um backend Go robusto e quer um frontend web rápido.Abordagem SSR (Ex: Next.js): Exigiria acoplar o frontend a um servidor Node.js, criando dois "backends" para gerenciar, ou forçar o Go a rodar JavaScript (o que é complexo).Abordagem SPA (Ex: React/Svelte puros): Enviaria um grande bundle de JS para o cliente, resultando em um Time-to-Interactive (TTI) lento, mesmo para páginas com conteúdo majoritariamente estático.Abordagem de Ilhas (Este Projeto): O Astro gera 90% da página como HTML estático (SSG). Apenas os componentes interativos (como o chat e o teste de carga) são "hidratados" no cliente. O Go simplesmente serve esses arquivos estáticos, mantendo a arquitetura simples e ultra-performática.🛠️ Stack de TecnologiaBackend (backend-go/)Go (Golang): O servidor monolítico.gorilla/websocket: Para comunicação em tempo real.net/http: Para servir APIs REST e os arquivos estáticos do frontend.Frontend (frontend/)Astro: O framework frontend para a "Arquitetura de Ilhas".Svelte: Usado para criar as "ilhas" interativas (componentes .svelte).TailwindCSS: Para estilização rápida da UI.📁 Estrutura do Projeto/
├── backend-go/     # O servidor monolítico Go
│   ├── main.go       # Ponto de entrada, rotas (API, WS, Estáticos)
│   ├── hub/          # Lógica do Hub WebSocket
│   └── handlers/     # Lógica do Handler WebSocket
│
└── frontend/       # O projeto Astro + Svelte
    ├── src/
    │   ├── components/ # As Ilhas (StaticCard.astro, LiveStatus.svelte, etc.)
    │   ├── layouts/    # Layout principal
    │   ├── pages/      # A página principal (index.astro)
    │   └── store.js    # Svelte Store para comunicação entre ilhas
    ├── astro.config.mjs
    └── tailwind.config.mjs
⚡ Como ExecutarVocê precisará de dois terminais abertos para executar o projeto.1. Backend (Go)Primeiro, inicie o servidor Go, que servirá tudo na porta 8080.# 1. Navegue até a pasta do backend
cd backend-go

# 2. Baixe as dependências (apenas na primeira vez)
go mod tidy

# 3. Inicie o servidor Go
go run .
O servidor Go estará rodando em http://localhost:8080.2. Frontend (Astro)Em outro terminal, você precisa construir (build) o frontend. Não estamos usando npm run dev; estamos gerando os arquivos estáticos que o Go servirá.# 1. Navegue até a pasta do frontend
cd frontend

# 2. Instale as dependências (apenas na primeira vez)
npm install

# 3. Execute o build de produção
npm run build
Isso criará uma pasta frontend/dist. O servidor Go já está configurado (em main.go) para servir os arquivos desta pasta.3. Veja a DemoCom o servidor Go rodando, abra seu navegador e acesse:http://localhost:8080(Não acesse a porta de desenvolvimento do Astro, pois não estamos usando-a).✨ Funcionalidades da DemonstraçãoAo abrir http://localhost:8080, você verá os seguintes conceitos em ação:Ilha Morta (0-KB JS)O StaticCard.astro é HTML e CSS puros. Inspecione a página: nenhum JavaScript é carregado para este componente.Ilhas Interativas (Svelte)O LiveStatus.svelte (Ilha 1) e o LargeList.svelte (Ilha 2) são "hidratados" e se tornam aplicações Svelte independentes na página.Comunicação Go -> Svelte (WebSocket)A Ilha 1 (LiveStatus) se conecta ao endpoint /ws do Go.Você verá o "Status do Backend" sendo atualizado a cada 2 segundos, provando a comunicação em tempo real do Go para o Svelte.O chat "Broadcast" também usa este WebSocket.Comunicação Svelte -> Go (REST)A Ilha 2 (LargeList) chama a API /api/large-list?size=... do Go para realizar o teste de estresse.Comunicação Ilha -> Ilha (Svelte Store)Quando a Ilha 2 termina o teste de carga (fetch + renderização), ela escreve os resultados em store.js.A Ilha 1 (LiveStatus) está ouvindo esse store e exibe os resultados do teste em seu próprio "Log do Teste de Performance", provando que ilhas desconectadas podem se comunicar.