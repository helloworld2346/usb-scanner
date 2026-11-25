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
    { id: 'rules', label: 'Rules' },  
    { id: 'history', label: 'Lịch sử' },  
  ]  
</script>  
  
<div class="shell">  
  <header>  
    <div class="brand">  
      <img src={logo} alt="" />  
      <div>  
        <div class="name">SECRET SCANNER</div>  
        <div class="sub">Kiểm tra dấu hiệu mật · TT 115/2026/TT-BQP</div>  
      </div>  
    </div>  
    <nav>  
      {#each tabs as t}  
        <button class:active={tab === t.id} onclick={() => (tab = t.id)}>{t.label}</button>  
      {/each}  
    </nav>  
    <div class="ver">v0.1</div>  
  </header>  
  
  <main>  
    {#if tab === 'scan'}<Scan ondone={() => (tab = 'results')} />{/if}  
    {#if tab === 'results'}<Results />{/if}  
    {#if tab === 'rules'}<Rules />{/if}  
    {#if tab === 'history'}<History />{/if}  
  </main>  
</div>  
  
<style>  
  .shell { min-height: 100vh; display: flex; flex-direction: column; }  
  header {  
    display: flex; align-items: center; gap: 32px;  
    background: linear-gradient(90deg, #141c28 0%, #1d2a3d 70%, #233550 100%);  
    color: #fff; padding: 0 24px; height: 64px;  
    border-bottom: 3px solid #c0392b;  
  }  
  .brand { display: flex; align-items: center; gap: 12px; }  
  .brand img { width: 38px; height: 38px; border-radius: 8px; }  
  .name { font-weight: 800; font-size: 15px; letter-spacing: 1.5px; }  
  .sub { font-size: 11px; color: #8fa3bd; margin-top: 1px; }  
  nav { display: flex; gap: 4px; flex: 1; }  
  nav button {  
    padding: 8px 18px; border: 0; border-radius: 6px;  
    background: transparent; color: #b8c4d6; font-size: 14px; font-weight: 500;  
    cursor: pointer;  
  }  
  nav button:hover { color: #fff; background: #ffffff14; }  
  nav button.active { background: #c0392b; color: #fff; }  
  .ver { font-size: 11px; color: #5a6a82; }  
  main { flex: 1; padding: 28px 32px; max-width: 1200px; width: 100%; margin: 0 auto; }  
</style>  