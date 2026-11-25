<script>  
  import Scan from './tabs/Scan.svelte'  
  import Results from './tabs/Results.svelte'  
  import Rules from './tabs/Rules.svelte'  
  import History from './tabs/History.svelte'  
  import logo from './assets/logo.png'  
  
  let tab = 'scan'  
  const tabs = [  
    { id: 'scan', label: 'Quét', icon: '⌕' },  
    { id: 'results', label: 'Kết quả', icon: '☰' },  
    { id: 'rules', label: 'Rules', icon: '⚙' },  
    { id: 'history', label: 'Lịch sử', icon: '◷' },  
  ]  
</script>  
  
<div class="layout">  
  <aside>  
    <div class="brand">  
      <img src={logo} alt="logo" />  
      <div>  
        <div class="brand-name">SECRET SCANNER</div>  
        <div class="brand-sub">USB Audit Tool · TT115</div>  
      </div>  
    </div>  
    <nav>  
      {#each tabs as t}  
        <button class:active={tab === t.id} on:click={() => (tab = t.id)}>  
          <span class="icon">{t.icon}</span>{t.label}  
        </button>  
      {/each}  
    </nav>  
    <div class="aside-foot">v0.1 · BQP</div>  
  </aside>  
  
  <div class="content">  
    <header class="banner">  
      <div class="banner-title">Kiểm tra dấu hiệu mật trên tài liệu</div>  
      <div class="banner-sub">Phát hiện MẬT · TỐI MẬT · TUYỆT MẬT theo Thông tư 115/2026/TT-BQP</div>  
    </header>  
    <main>  
      {#if tab === 'scan'}<Scan ondone={() => (tab = 'results')} />{/if}  
      {#if tab === 'results'}<Results />{/if}  
      {#if tab === 'rules'}<Rules />{/if}  
      {#if tab === 'history'}<History />{/if}  
    </main>  
  </div>  
</div>  
  
<style>  
  .layout { display: flex; min-height: 100vh; }  
  aside {  
    width: 220px; background: #1a2332; color: #cfd8e3;  
    display: flex; flex-direction: column; flex-shrink: 0;  
  }  
  .brand { display: flex; gap: 10px; align-items: center; padding: 18px 16px; border-bottom: 1px solid #2a3648; }  
  .brand img { width: 40px; height: 40px; border-radius: 8px; }  
  .brand-name { font-weight: 700; font-size: 13px; color: #fff; letter-spacing: 0.5px; }  
  .brand-sub { font-size: 11px; color: #7d8ba0; margin-top: 2px; }  
  nav { flex: 1; padding: 12px 8px; }  
  nav button {  
    display: flex; align-items: center; gap: 10px; width: 100%;  
    padding: 10px 12px; margin-bottom: 4px; border: 0; border-radius: 8px;  
    background: transparent; color: #cfd8e3; font-size: 14px;  
    cursor: pointer; text-align: left;  
  }  
  nav button:hover { background: #24304a; }  
  nav button.active { background: #2f6fed; color: #fff; }  
  .icon { width: 18px; text-align: center; }  
  .aside-foot { padding: 14px 16px; font-size: 11px; color: #5a6a82; border-top: 1px solid #2a3648; }  
  
  .content { flex: 1; display: flex; flex-direction: column; min-width: 0; }  
  .banner {  
    background: linear-gradient(120deg, #2f6fed 0%, #1a4fc4 60%, #123a96 100%);  
    color: #fff; padding: 22px 28px;  
  }  
  .banner-title { font-size: 20px; font-weight: 700; }  
  .banner-sub { font-size: 13px; opacity: 0.85; margin-top: 4px; }  
  main { flex: 1; padding: 24px 28px; overflow: auto; background: #f4f6fa; }  
</style>  