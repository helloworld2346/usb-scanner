<script>
  import Scan from './tabs/Scan.svelte'
  import Results from './tabs/Results.svelte'
  import Rules from './tabs/Rules.svelte'
  import History from './tabs/History.svelte'
  import logo from './assets/logo.png'

  let tab = $state('scan')
  const tabs = [
    { id: 'scan', label: 'QUÉT' },
    { id: 'results', label: 'KẾT QUẢ' },
    { id: 'rules', label: 'RULES' },
    { id: 'history', label: 'LỊCH SỬ' },
  ]
</script>

<header>
  <div class="band">
    <img src={logo} alt="logo" />
    <div>
      <h1>USB SECRET SCANNER</h1>
      <p>KIỂM TRA DẤU MẬT TÀI LIỆU · TT115/2026/TT-BQP</p>
    </div>
    <div class="rank">★★★</div>
  </div>
  <nav>
    {#each tabs as t}
      <button class:active={tab === t.id} onclick={() => (tab = t.id)}>{t.label}</button>
    {/each}
  </nav>
</header>

<main>
  {#if tab === 'scan'}<Scan ondone={() => (tab = 'results')} />{/if}
  {#if tab === 'results'}<Results />{/if}
  {#if tab === 'rules'}<Rules />{/if}
  {#if tab === 'history'}<History />{/if}
</main>

<style>
  header { border-bottom: 3px solid var(--khaki); }
  .band {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 14px 24px;
    background: linear-gradient(180deg, #3a4130, #2b2f23);
  }
  .band img { width: 44px; height: 44px; }
  .band h1 { margin: 0; font-size: 20px; color: var(--khaki); }
  .band p { margin: 2px 0 0; font-size: 11px; color: var(--muted); letter-spacing: 1px; }
  .rank { margin-left: auto; color: var(--khaki); font-size: 20px; letter-spacing: 6px; }
  nav { display: flex; background: var(--bg-soft); }
  nav button {
    flex: 1;
    padding: 10px;
    border: 0;
    border-right: 1px solid var(--card-border);
    background: transparent;
    color: var(--muted);
    cursor: pointer;
    font-size: 12px;
  }
  nav button.active { background: var(--khaki); color: #2b2f23; font-weight: 700; }
  nav button:hover:not(.active) { color: var(--ink); background: rgba(201, 180, 88, 0.08); }
  main { max-width: 1100px; margin: 0 auto; padding: 20px; }
</style>
