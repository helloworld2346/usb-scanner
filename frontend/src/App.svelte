<script>  
  import Scan from './tabs/Scan.svelte'  
  import Results from './tabs/Results.svelte'  
  import Rules from './tabs/Rules.svelte'  
  import History from './tabs/History.svelte'  
  import logo from './assets/logo.png'  
  
  let tab = $state('scan')  
  const tabs = [  
    { id: 'scan', label: 'Quét' },  
    { id: 'results', label: 'Kết quả' },  
    { id: 'rules', label: 'Quy tắc' },  
    { id: 'history', label: 'Lịch sử' },  
  ]  
</script>  
  
<div class="shell">  
  <header>  
    <div class="brand">  
      <img src={logo} alt="logo" />  
      <div>  
        <h1>USB Secret Scanner</h1>  
        <p>Kiểm tra tài liệu có dấu mật trên thiết bị USB</p>  
      </div>  
    </div>  
    <nav>  
      {#each tabs as t}  
        <button class:active={tab === t.id} onclick={() => (tab = t.id)}>{t.label}</button>  
      {/each}  
    </nav>  
  </header>  
  
  <main>  
    {#if tab === 'scan'}<Scan ondone={() => (tab = 'results')} />  
    {:else if tab === 'results'}<Results />  
    {:else if tab === 'rules'}<Rules />  
    {:else}<History />{/if}  
  </main>  
</div>  
  
<style>  
  .shell { max-width: 1180px; margin: 0 auto; padding: 24px 28px 48px; }  
  header {  
    display: flex; align-items: center; justify-content: space-between;  
    gap: 20px; flex-wrap: wrap; margin-bottom: 24px;  
  }  
  .brand { display: flex; align-items: center; gap: 14px; }  
  .brand img {  
    width: 46px; height: 46px; border-radius: 12px;  
    background: #fff; padding: 5px; box-shadow: var(--shadow);  
  }  
  .brand h1 { margin: 0; font-size: 19px; font-weight: 800; letter-spacing: -0.3px; }  
  .brand p { margin: 2px 0 0; font-size: 12px; color: var(--muted); }  
  nav {  
    display: flex; gap: 4px; background: var(--card);  
    border: 1px solid var(--card-border); border-radius: 12px;  
    padding: 4px; box-shadow: var(--shadow);  
  }  
  nav button {  
    padding: 8px 18px; font-size: 13px; font-weight: 600;  
    color: var(--muted); background: transparent; border-radius: 9px;  
  }  
  nav button:hover { color: var(--ink); }  
  nav button.active { background: var(--accent); color: #fff; }  
  main { display: flex; flex-direction: column; gap: 16px; }  
</style>  