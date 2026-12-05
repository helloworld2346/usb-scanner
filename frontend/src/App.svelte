<script>  
  import Scan from './tabs/Scan.svelte'  
  import Rules from './tabs/Rules.svelte'  
  import History from './tabs/History.svelte'  
  import Settings from './tabs/Settings.svelte'
  import logo from './assets/logo.png'  
  
  let tab = $state('scan')  
  const tabs = [  
    { id: 'scan', label: 'Quét' },  
    { id: 'rules', label: 'Quy tắc' },  
    { id: 'history', label: 'Lịch sử' },  
    { id: 'settings', label: 'Cài đặt' },
  ]  
</script>  
  
<div class="shell">  
  <header>  
    <img src={logo} alt="logo" class="logo" />  
    <div class="brand-text">  
      <h1>Quét Dấu Mật Tài Liệu</h1>  
      <p>Phát hiện dấu hiệu mật trong tài liệu trên ổ đĩa & USB</p>  
    </div>  
  </header>  
  
  <nav>  
    <div class="nav-pill">  
      {#each tabs as t}  
        <button class:active={tab === t.id} onclick={() => (tab = t.id)}>  
          {t.label}  
        </button>  
      {/each}  
    </div>  
  </nav>  
  
  <main>  
    {#if tab === 'scan'}  
      <Scan ondone={() => (tab = 'history')} />  
    {:else if tab === 'rules'}  
      <Rules />  
    {:else if tab === 'history'}
      <History />  
    {:else}
      <Settings />
    {/if}  
  </main>  
</div>  
  
<style>  
  .shell {  
    max-width: 1180px; margin: 0 auto;  
    padding: 24px 28px 48px;  
    display: flex; flex-direction: column; gap: 20px;  
  }  
  
  header {  
    display: flex; align-items: center; gap: 18px;  
  }  
  .logo {  
    width: 64px; height: 64px; object-fit: contain;  
    filter: drop-shadow(0 4px 10px rgba(75, 83, 32, 0.25));  
  }  
  .brand-text h1 {  
    font-size: 24px; font-weight: 800; letter-spacing: -0.3px;  
    color: var(--text);  
  }  
  .brand-text p {  
    font-size: 13px; color: var(--muted); margin-top: 3px;  
  }  
  
  nav { display: flex; justify-content: center; }  
  .nav-pill {  
    display: flex; gap: 4px;  
    background: #fff; padding: 5px;  
    border-radius: 999px;  
    border: 1px solid #e5e9f2;  
    box-shadow: 0 2px 10px rgba(15, 23, 42, 0.06);  
  }  
  .nav-pill button {  
    padding: 8px 26px; font-size: 14px; font-weight: 600;  
    color: var(--muted); background: none;  
    border-radius: 999px;  
    transition: all 0.18s;  
  }  
  .nav-pill button:hover { color: var(--accent); }  
  .nav-pill button.active {  
    background: var(--accent); color: #fff;  
    box-shadow: 0 2px 8px rgba(75, 83, 32, 0.35);  
  }  
  
  main { display: flex; flex-direction: column; gap: 16px; }  
</style>  