<script>
  import { tick } from 'svelte';
  import { testLogStore } from '../stores/store.js'; // Importa o Store

  // --- Estado do Componente ---
  let listItems = []; // Armazena os itens da API
  let isLoading = false;
  let statusMessage = "Pronto para testar.";

  // --- Funções de Teste ---

  /** Limpa o estado */
  function resetList() {
    listItems = [];
    statusMessage = "Pronto para testar.";
    // Limpa o log de performance no store
    testLogStore.set([]);
  }

  /**
   * Executa o teste de carga
   * @param {number} size O número de itens a solicitar
   */
  async function runTest(size) {
    if (isLoading) return;

    isLoading = true;
    listItems = []; // Limpa a lista anterior
    const sizeFormatted = size.toLocaleString('pt-BR');
    statusMessage = `Iniciando teste de ${sizeFormatted} itens...`;
    
    // Limpa o log e adiciona a primeira entrada
    testLogStore.set([`[Teste: ${sizeFormatted} itens] Iniciado...`]);

    try {
      // --- 1. Medição de Fetch ---
      const fetchStart = performance.now();
      statusMessage = `[1/3] Buscando ${sizeFormatted} itens da API Go...`;
      
      const response = await fetch(`/api/large-list?size=${size}`);
      if (!response.ok) {
        throw new Error(`Erro de rede: ${response.statusText}`);
      }
      
      const data = await response.json();
      const fetchEnd = performance.now();
      const fetchTime = fetchEnd - fetchStart;

      statusMessage = `[2/3] API Go respondeu em ${fetchTime.toFixed(2)} ms. Renderizando...`;
      testLogStore.update(logs => [
        ...logs, 
        `API Fetch: ${fetchTime.toFixed(2)} ms (${(fetchTime / 1000).toFixed(2)} s)`
      ]);
      
      // --- 2. Medição de Renderização ---
      // Força o Svelte a esperar o próximo "tick" do DOM antes de renderizar
      await tick(); 
      const renderStart = performance.now();

      // Esta linha é o que dispara a renderização do Svelte
      listItems = data; 
      
      // Espera o DOM ser totalmente atualizado após a atribuição
      await tick(); 
      const renderEnd = performance.now();
      const renderTime = renderEnd - renderStart;

      statusMessage = `[3/3] Teste concluído.`;
      
      // --- 3. Resultados Finais ---
      const totalTime = fetchTime + renderTime;

      testLogStore.update(logs => [
        ...logs,
        `Render Svelte: ${renderTime.toFixed(2)} ms (${(renderTime / 1000).toFixed(2)} s)`,
        `---`,
        `Total: ${totalTime.toFixed(2)} ms (${(totalTime / 1000).toFixed(2)} s)`,
        `[Teste Concluído] - Veja os resultados na Ilha 1.`
      ]);

    } catch (error) {
      console.error('Erro no teste de performance:', error);
      statusMessage = `Erro: ${error.message}`;
      testLogStore.update(logs => [...logs, `Erro: ${error.message}`]);
    } finally {
      isLoading = false;
    }
  }
</script>

<div class="bg-gray-800 border border-gray-700 rounded-lg p-6 shadow-lg flex flex-col h-full">
  <div class="pb-4 mb-4 border-b border-gray-700">
    <h3 class="text-xl font-bold text-white">Ilha 2: Teste de Carga (LargeList.svelte)</h3>
  </div>

  <div class="flex flex-col h-full">
    <!-- Controles -->
    <div class="mb-4">
      <p class="text-sm text-gray-400 mb-3">
        Clique para buscar e renderizar uma lista grande da API Go 
        (<code class="bg-gray-900 text-yellow-400 px-2 py-1 rounded-md text-sm">/api/large-list</code>). Os resultados aparecerão no log da Ilha 1.
      </p>
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <button 
          class="px-3 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed bg-blue-600 hover:bg-blue-500 focus:ring-blue-500" 
          on:click={() => runTest(10000)} 
          disabled={isLoading}>
          10.000 Itens
        </button>
        <button 
          class="px-3 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed bg-blue-600 hover:bg-blue-500 focus:ring-blue-500" 
          on:click={() => runTest(100000)} 
          disabled={isLoading}>
          100.000 Itens
        </button>
        <button 
          class="px-3 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed bg-blue-600 hover:bg-blue-500 focus:ring-blue-500" 
          on:click={() => runTest(1000000)} 
          disabled={isLoading}>
          1.000.000 Itens
        </button>
        <button 
          class="px-3 py-2 rounded-md font-semibold text-white shadow-md transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-800 disabled:opacity-50 disabled:cursor-not-allowed bg-red-600 hover:bg-red-500 focus:ring-red-500" 
          on:click={resetList} 
          disabled={isLoading}>
          Resetar
        </button>
      </div>
    </div>

    <!-- Status e Lista -->
    <div class="flex-grow flex flex-col min-h-[250px]">
      <div class="flex justify-between items-center mb-2">
        <label for="list-output" class="block text-sm font-medium text-gray-300">Visualização da Lista ({listItems.length} itens)</label>
        <span class="text-sm text-gray-400 italic">{statusMessage}</span>
      </div>
      
      <!-- Box da Lista -->
      <div id="list-output" class="bg-gray-900/50 border border-gray-700 rounded-lg overflow-y-auto font-mono text-sm p-2 flex-grow">
        {#if isLoading && listItems.length === 0}
          <div class="flex flex-col items-center justify-center h-full text-gray-400">
            <div class="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin mb-3"></div>
            <span>{statusMessage}</span>
          </div>
        {/if}
        
        {#if listItems.length > 0}
          <ul>
            {#each listItems as item (item.id)}
              <li class="flex justify-between items-center p-2 border-b border-gray-700/50">
                <span class="font-semibold text-white">ID: {item.id}</span>
                <span class="text-gray-300">{item.name}</span>
                <span class="font-mono text-yellow-400 text-xs">{item.sku}</span>
              </li>
            {/each}
          </ul>
        {:else if !isLoading}
          <span class="text-gray-500 italic p-2">A lista de itens aparecerá aqui.</span>
        {/if}
      </div>
    </div>
  </div>
</div>