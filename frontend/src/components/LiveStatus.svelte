<script>
  import { onMount, tick } from 'svelte';
  // CORREÇÃO DE CAMINHO: Baseado nos arquivos do projeto, o store.js está na raiz do /src, não em /stores
  import { testLogStore } from '../stores/store.js'; // Importa o Svelte Store

  // --- Estado do WebSocket ---
  let ws;
  let backendStatus = "Conectando ao Go...";

  // --- Estado dos Logs ---
  let generalLog = []; // Log para TUDO (sistema, status, chat)
  let chatLog = [];    // Log apenas para chat (broadcasts)
  let performanceLog = []; // Log para resultados do $testLogStore

  // --- Estado do Input ---
  let messageInput = "";

  // --- Referências de Elementos (para scroll manual) ---
  let logContainer;
  let chatContainer;
  let perfContainer;

  // --- Funções Auxiliares ---

  /** Retorna um timestamp formatado */
  function getTimestamp() {
    return new Date().toLocaleTimeString('pt-BR', { hour12: false });
  }

  /**
   * Força a rolagem de um elemento para o final.
   * * Crítico: Usamos tick() para esperar o DOM ser atualizado ANTES de rolar.
   */
  async function scrollToBottom(element) {
    await tick(); // Espera o Svelte atualizar o DOM
    if (element) {
      element.scrollTop = element.scrollHeight;
    }
  }

  // --- Lógica do WebSocket ---

  onMount(() => {
    // Constrói a URL do WebSocket.
    // Em produção (servido pelo Go), location.host será "localhost:8080".
    // Em dev (Astro), o proxy lidará com isso.
    const wsProtocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${wsProtocol}//${location.host}/ws`;

    console.log(`Conectando ao WebSocket em: ${wsUrl}`);
    ws = new WebSocket(wsUrl);

    ws.onopen = () => {
      console.log('WebSocket Conectado');
      const logEntry = {
        time: getTimestamp(),
        type: 'system',
        payload: 'Conexão WebSocket estabelecida com o servidor Go.',
      };
      generalLog = [...generalLog, logEntry];
      scrollToBottom(logContainer);
    };

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        const logEntry = {
          time: getTimestamp(),
          type: msg.type || 'unknown',
          payload: msg.payload,
        };

        // 1. Adiciona TUDO ao log geral
        generalLog = [...generalLog, logEntry];
        scrollToBottom(logContainer); // Scroll manual

        // 2. Processa a mensagem
        switch (msg.type) {
          case 'status':
            // Atualiza o status do backend
            backendStatus = msg.payload;
            break;
          case 'broadcast':
            // Adiciona ao log de chat
            chatLog = [...chatLog, logEntry];
            scrollToBottom(chatContainer); // Scroll manual
            break;
          case 'system':
            // Já foi logado no geral, nada mais a fazer
            break;
        }
      } catch (e) {
        console.error('Erro ao parsear JSON do WebSocket:', e);
      }
    };

    ws.onclose = () => {
      console.log('WebSocket Desconectado');
      backendStatus = "Desconectado. Tentando reconectar...";
      const logEntry = {
        time: getTimestamp(),
        type: 'system',
        payload: 'Conexão WebSocket perdida. Verifique o console do Go.',
      };
      generalLog = [...generalLog, logEntry];
      scrollToBottom(logContainer);
      // (Em um app real, aqui teria lógica de reconexão)
    };

    ws.onerror = (error) => {
      console.error('Erro no WebSocket:', error);
      const logEntry = {
        time: getTimestamp(),
        type: 'system',
        payload: 'Erro na conexão WebSocket.',
      };
      generalLog = [...generalLog, logEntry];
      scrollToBottom(logContainer);
    };

    // --- Assinatura do Store ---
    // Ouve o store 'testLogStore' e atualiza o 'performanceLog'
    testLogStore.subscribe(logs => {
      performanceLog = logs;
      scrollToBottom(perfContainer); // Scroll manual
    });

    // Limpa o WebSocket ao destruir o componente
    return () => {
      if (ws) {
        ws.close();
      }
    };
  });

  /** Envia uma mensagem JSON para o WebSocket */
  function sendMessage(action, payload) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ action, payload }));
    } else {
      console.error('WebSocket não está aberto. Não foi possível enviar.');
    }
  }

  // --- Funções de Evento (Input/Botões) ---

  function sendPrivateMessage() {
    if (messageInput.trim() === '') return;
    sendMessage('private', messageInput);
    messageInput = ''; // Limpa o input
  }

  function sendBroadcastMessage() {
    if (messageInput.trim() === '') return;
    sendMessage('broadcast', messageInput);
    messageInput = ''; // Limpa o input
  }

  /**
   * * Correção de Bug: Previne o "Enter" de submeter um formulário
   * e envia a mensagem de broadcast.
   */
  function handleKeydown(event) {
    if (event.key === 'Enter') {
      event.preventDefault(); // Impede o comportamento padrão
      sendBroadcastMessage(); // Envia a mensagem
    }
  }

  // --- Função de Estilo ---
  // Colore as entradas de log
  function getLogClass(type) {
    switch (type) {
      case 'system': return 'text-blue-400';
      case 'status': return 'text-cyan-400';
      case 'broadcast': return 'text-green-400';
      default: return 'text-gray-400';
    }
  }
</script>

<!-- 
  Este é o HTML da "Ilha". 
  Todas as classes @apply foram movidas para cá.
-->
<div class="bg-gray-800 border border-gray-700 rounded-lg p-6 shadow-lg">
  <div class="pb-4 mb-4 border-b border-gray-700 flex flex-col sm:flex-row justify-between items-start sm:items-center">
    <h3 class="text-xl font-bold text-white mb-2 sm:mb-0">Ilha 1: Status em Tempo Real (LiveStatus.svelte)</h3>
    <div class="text-sm text-gray-400">
      <span>Status do Backend:</span>
      <span class="font-mono text-blue-400 ml-2 px-2 py-0.5 bg-gray-900 rounded">{backendStatus}</span>
    </div>
  </div>

  <!-- Layout da Ilha: 2 colunas em desktop -->
  <div class="grid grid-cols-1 md:grid-cols-2 gap-6">

    <!-- Coluna 1: Logs Gerais e de Performance -->
    <div class="flex flex-col gap-6">
      
      <!-- Log de Mensagens em Tempo Real (Geral) -->
      <div>
        <label for="general-log" class="block text-sm font-medium text-gray-300 mb-2">Log de Mensagens em Tempo Real (Tudo)</label>
        <div bind:this={logContainer} id="general-log" class="bg-gray-900/50 border border-gray-700 rounded-lg h-48 overflow-y-auto font-mono text-sm p-2">
          {#if generalLog.length === 0}
            <span class="text-gray-500 italic p-2">Aguardando mensagens do servidor Go...</span>
          {/if}
          {#each generalLog as log, i (i)}
            <div class="flex justify-between items-start mb-1">
              <span class="text-gray-500 mr-2 flex-shrink-0">{log.time}</span>
              <span class="text-left flex-grow break-words {getLogClass(log.type)}">
                <strong class="font-semibold capitalize">{log.type}:</strong> {log.payload}
              </span>
            </div>
          {/each}
        </div>
      </div>

      <!-- Log do Teste de Performance (lendo do Store) -->
      <div>
        <label for="perf-log" class="block text-sm font-medium text-gray-300 mb-2">Log do Teste de Performance (lendo do Store)</label>
        <div bind:this={perfContainer} id="perf-log" class="bg-gray-900/50 border border-gray-700 rounded-lg h-32 overflow-y-auto font-mono text-sm p-2">
          {#if performanceLog.length === 0}
            <span class="text-gray-500 italic p-2">Aguardando resultados do Teste de Lista...</span>
          {/if}
          {#each performanceLog as log (log)}
            <div class="flex justify-between items-start mb-1">
              <span class="text-left flex-grow break-words text-yellow-400">{log}</span>
            </div>
          {/each}
        </div>
      </div>
    </div>

    <!-- Coluna 2: Teste de Comunicação (Chat) -->
    <div class="flex flex-col gap-6">
      <label class="block text-sm font-medium text-gray-300 mb-2">Teste de Comunicação (Chat)</label>
      
      <!-- Histórico do Chat -->
      <div class="flex flex-col flex-grow min-h-[200px]">
        <div bind:this={chatContainer} class="bg-gray-900/50 border border-gray-700 rounded-lg h-48 overflow-y-auto font-mono text-sm p-2 flex-grow">
          {#if chatLog.length === 0}
            <span class="text-gray-500 italic p-2">Envie uma mensagem (broadcast) para iniciar o chat...</span>
          {/if}
          {#each chatLog as log (log.time + log.payload)}
            <div class="flex justify-between items-start mb-1">
              <span class="text-gray-500 mr-2 flex-shrink-0">{log.time}</span>
              <span class="text-left flex-grow break-words {getLogClass(log.type)}">
                <strong>Você (Broadcast):</strong> {log.payload}
              </span>
            </div>
          {/each}
        </div>
      </div>
      
      <!-- Input e Botões -->
      <div class="flex flex-col gap-3">
        <input
          type="text"
          bind:value={messageInput}
          on:keydown={handleKeydown}
          placeholder="Digite sua mensagem aqui..."
          class="w-full px-3 py-2 bg-gray-700 border border-gray-600 rounded-md text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
        />
        <div class="flex gap-3">
          <!-- 
            * Correção de Bug: type="button" impede que o 'Enter' 
            * (se não fosse tratado) acione o primeiro botão.
          -->
          <button 
            type="button" 
            on:click={sendPrivateMessage} 
            class="px-4 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 bg-purple-600 hover:bg-purple-500 focus:ring-purple-500 w-1/2">
            Enviar (Privado)
          </button>
          <button 
            type="button" 
            on:click={sendBroadcastMessage} 
            class="px-4 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 bg-green-600 hover:bg-green-500 focus:ring-green-500 w-1/2">
            Enviar (Broadcast)
          </button>
        </div>
        <p class="text-xs text-gray-400 text-center">
          'Privado' envia ao Go (veja o console do Go). 'Broadcast' envia a todos (inclusive você).
        </p>
      </div>
    </div>

  </div>
</div>

<!-- 
  CSS "Scoped" (via Svelte) e "Global" (via Tailwind @apply) 
  Todos os @apply foram movidos para o HTML acima.
-->
<style>
  /* Deixamos o 'word-break' aqui porque é mais complexo de 
    replicar com classes do Tailwind e é um bom candidato
    para CSS escopado.
  */
  .log-payload {
    word-break: break-word;
  }

  /* O 'scroll-behavior' também é um bom candidato para 
    ficar aqui, já que não é uma classe do Tailwind.
  */
  .log-box {
    scroll-behavior: smooth;
  }
  
  /* Ajuste de altura específico para o log-box dentro do chat
    para garantir que ele cresça corretamente.
  */
  .flex-grow.log-box {
    height: auto; /* Permite crescer */
  }
</style>