<script>  
  import Scan from './tabs/Scan.svelte'  
  import Results from './tabs/Results.svelte'  
  import Rules from './tabs/Rules.svelte'  
  import History from './tabs/History.svelte'  
  
  let tab = 'scan'  
  const tabs = [  
    { id: 'scan', label: 'Quét' },  
    { id: 'results', label: 'Kết quả' },  
    { id: 'rules', label: 'Rules' },  
    { id: 'history', label: 'Lịch sử & Cài đặt' },  
  ]  
</script>  
  
<nav>  
  {#each tabs as t}  
    <button class:active={tab === t.id} on:click={() => (tab = t.id)}>{t.label}</button>  
  {/each}  
</nav>  
  
<main>  
  {#if tab === 'scan'}<Scan on:done={() => (tab = 'results')} />{/if}  
  {#if tab === 'results'}<Results />{/if}  
  {#if tab === 'rules'}<Rules />{/if}  
  {#if tab === 'history'}<History />{/if}  
</main>  
  
<style>  
  nav { display: flex; gap: 4px; padding: 8px; border-bottom: 1px solid #ccc; }  
  nav button { padding: 6px 16px; border: 1px solid #ccc; background: #f5f5f5; cursor: pointer; }  
  nav button.active { background: #333; color: #fff; }  
  main { padding: 16px; }  
</style>  