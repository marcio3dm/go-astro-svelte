import { writable } from 'svelte/store';

/**
 * store.js
 * * Este arquivo cria um Svelte Store 'writable'.
 * O objetivo é permitir que o componente LargeList.svelte (Ilha 2)
 * comunique os resultados do seu teste de performance (Fetch/Render)
 * para o componente LiveStatus.svelte (Ilha 1), que exibirá esses
 * resultados em seu próprio log.
 * * Isso demonstra a comunicação entre ilhas desconectadas
 * através de um nano-store reativo.
 */

// Cria e exporta o store. Inicializa com um array vazio.
export const testLogStore = writable([]);   
