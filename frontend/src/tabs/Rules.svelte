<script>  
  import { onMount } from 'svelte'  
  import { ListRules } from '../../wailsjs/go/main/App'  
  
  let rules = $state([])  
  let testText = $state('')  
  let search = $state('')  
  
  onMount(async () => {  
    try {  
      rules = (await ListRules()) || []  
    } catch { rules = [] }  
  })  
  
  function testRule(r) {  
    if (!testText) return false  
    try {  
      if (r.is_regex) {  
        const re = new RegExp(r.pattern, r.case_sensitive ? '' : 'i')  
        return re.test(testText)  
      }  
      const hay = r.case_sensitive ? testText : testText.toLowerCase()  
      const needle = r.case_sensitive ? r.pattern : r.pattern.toLowerCase()  
      return hay.includes(needle)  
    } catch { return false }  
  }  
  
  let filtered = $derived(rules.filter(r =>  
    !search ||  
    r.id.toLowerCase().includes(search.toLowerCase()) ||  
    r.pattern.toLowerCase().includes(search.toLowerCase())  
  ))  
  
  let matched = $derived(testText ? filtered.filter(testRule) : [])  
  
  let stats = $derived({  
    total: rules.length,  
    regex: rules.filter(r => r.is_regex).length,  
    text: rules.filter(r => !r.is_regex).length,  
  })  
  
  function caseBadge(c) {  
    switch (c) {  
      case 'TUYET_MAT': return 'p'  
      case 'TOI_MAT': return 'r'  
      case 'MAT': return 'y'  
      case 'NGHI_NGO': return 'n'  
      default: return 'o'  
    }  
  }  
  
  function caseLabel(c) {  
    switch (c) {  
      case 'TUYET_MAT': return 'TUYỆT MẬT'  
      case 'TOI_MAT': return 'TỐI MẬT'  
      case 'MAT': return 'MẬT'  
      case 'NGHI_NGO': return 'NGHI NGỜ'  
      default: return c || '—'  
    }  
  }  
</script>  
  
<div class="rules-page">  
  <!-- Header + stats -->  
  <div class="page-head">  
    <div>  
      <h2>Quy tắc phát hiện</h2>  
      <p class="muted">Bộ pattern dùng để chấm điểm nội dung tài liệu</p>  
    </div>  
    <div class="head-stats">  
      <div class="hstat">  
        <span class="hnum">{stats.total}</span>  
        <span class="hlabel">Quy tắc</span>  
      </div>  
      <div class="hstat">  
        <span class="hnum">{stats.regex}</span>  
        <span class="hlabel">Regex</span>  
      </div>  
      <div class="hstat">  
        <span class="hnum">{stats.text}</span>  
        <span class="hlabel">Văn bản</span>  
      </div>  
    </div>  
  </div>  
  
  <!-- Tester -->  
  <div class="tester" class:tester-active={testText}>  
    <div class="tester-head">  
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">  
        <path d="M9 3H5a2 2 0 0 0-2 2v4m18 0V5a2 2 0 0 0-2-2h-4m0 18h4a2 2 0 0 0 2-2v-4M3 15v4a2 2 0 0 0 2 2h4"/>  
      </svg>  
      <span>Kiểm thử quy tắc</span>  
      {#if testText}  
        <span class="match-pill" class:has={matched.length > 0}>  
          {matched.length} match  
        </span>  
      {/if}  
    </div>  
    <textarea  
      bind:value={testText}  
      placeholder="Dán đoạn văn bản cần kiểm tra — các quy tắc match sẽ được tô sáng trong bảng bên dưới…"  
      rows="3"  
    ></textarea>  
    {#if testText && matched.length > 0}  
      <div class="chips">  
        {#each matched as m}  
          <span class="chip">{m.id}</span>  
        {/each}  
      </div>  
    {/if}  
  </div>  
  
  <!-- Search + table -->  
  <div class="card">  
    <div class="card-head">  
      <input class="search" bind:value={search} placeholder="Tìm theo ID hoặc pattern…" />  
      <span class="muted count">{filtered.length}/{rules.length}</span>  
    </div>  
  
    <div class="tbl-wrap">  
      <table class="tbl">  
        <thead>  
          <tr>  
            <th style="width:90px">ID</th>  
            <th>Pattern</th>  
            <th style="width:80px">Loại</th>  
            <th style="width:110px">Độ mật</th>  
            <th style="width:70px">Điểm</th>  
            <th style="width:60px"></th>  
          </tr>  
        </thead>  
        <tbody>  
          {#each filtered as r}  
            <tr class:hit={testRule(r)}>  
              <td><code class="rid">{r.id}</code></td>  
              <td class="pat"><code>{r.pattern}</code></td>  
              <td><span class="badge {r.is_regex ? 'b' : 'o'}">{r.is_regex ? 'regex' : 'text'}</span></td>  
              <td><span class="badge {caseBadge(r.case)}">{caseLabel(r.case)}</span></td>  
              <td><span class="score">{r.score}</span></td>  
              <td class="hitmark">{#if testRule(r)}✓{/if}</td>  
            </tr>  
          {:else}  
            <tr><td colspan="6" class="empty muted">  
              {rules.length === 0 ? 'Chưa có quy tắc nào' : 'Không khớp tìm kiếm'}  
            </td></tr>  
          {/each}  
        </tbody>  
      </table>  
    </div>  
  </div>  
</div>  
  
<style>  
  .rules-page { display: flex; flex-direction: column; gap: 16px; }  
  
  /* Header */  
  .page-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; }  
  .page-head h2 { font-size: 20px; font-weight: 800; letter-spacing: -0.3px; }  
  .page-head p { font-size: 13px; margin-top: 2px; }  
  .head-stats { display: flex; gap: 10px; }  
  .hstat {  
    background: #fff; border: 1px solid var(--border); border-radius: 10px;  
    padding: 8px 18px; text-align: center; min-width: 76px;  
  }  
  .hnum { display: block; font-size: 20px; font-weight: 800; }  
  .hlabel { font-size: 11px; font-weight: 600; color: var(--muted); text-transform: uppercase; letter-spacing: 0.4px; }  
  
  /* Tester */  
  .tester {  
    background: #fff; border: 1.5px dashed var(--border); border-radius: 12px;  
    padding: 14px 16px; display: flex; flex-direction: column; gap: 10px;  
    transition: border-color 0.2s, background 0.2s;  
  }  
  .tester-active { border-color: var(--accent); border-style: solid; background: var(--accent-soft); }  
  .tester-head {  
    display: flex; align-items: center; gap: 8px;  
    font-size: 13px; font-weight: 700; color: var(--muted);  
  }  
  .tester-active .tester-head { color: var(--accent); }  
  .match-pill {  
    margin-left: auto; padding: 2px 10px; border-radius: 999px;  
    font-size: 11px; font-weight: 700;  
    background: #f1f4f9; color: var(--muted);  
  }  
  .match-pill.has { background: #dcfce7; color: #15803d; }  
  .tester textarea {  
    width: 100%; resize: vertical; font-family: inherit; font-size: 13px;  
    padding: 10px 12px; border: 1px solid var(--border); border-radius: 8px;  
    background: #fff; box-sizing: border-box;  
  }  
  .tester textarea:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }  
  .chips { display: flex; flex-wrap: wrap; gap: 6px; }  
  .chip {  
    background: #dcfce7; color: #15803d; border: 1px solid #bbf7d0;  
    font-size: 12px; font-weight: 700; padding: 3px 10px; border-radius: 999px;  
  }  
  
  /* Table card */  
  .card { background: #fff; border: 1px solid var(--border); border-radius: 12px; overflow: hidden; }  
  .card-head {  
    display: flex; align-items: center; gap: 12px;  
    padding: 12px 16px; border-bottom: 1px solid var(--border);  
  }  
  .search {  
    flex: 1; max-width: 320px; padding: 8px 12px; font-size: 13px;  
    border: 1px solid var(--border); border-radius: 8px;  
  }  
  .search:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }  
  .count { margin-left: auto; font-size: 12px; }  
  
  .tbl-wrap { max-height: 58vh; overflow-y: auto; }  
  .tbl { width: 100%; border-collapse: collapse; font-size: 13px; }  
  .tbl th {  
    position: sticky; top: 0; z-index: 1;  
    background: #fafafa; text-align: left; padding: 10px 14px;  
    font-size: 11px; font-weight: 700; color: var(--muted);  
    text-transform: uppercase; letter-spacing: 0.4px;  
    border-bottom: 1px solid var(--border);  
  }  
  .tbl td { padding: 10px 14px; border-bottom: 1px solid #f1f4f9; vertical-align: middle; }  
  .tbl tbody tr:nth-child(even) { background: #fafbfd; }  
  .tbl tbody tr:hover { background: var(--accent-soft); }  
  .tbl tbody tr.hit { background: #f0fdf4; box-shadow: inset 3px 0 0 #22c55e; }  
  .tbl tbody tr.hit:hover { background: #dcfce7; }  
  
  .rid {  
    background: #f1f4f9; padding: 2px 8px; border-radius: 6px;  
    font-size: 12px; font-weight: 700;  
  }  
  .pat code { font-size: 12px; word-break: break-all; color: #334155; }  
  .score {  
    display: inline-block; min-width: 34px; text-align: center;  
    background: #f1f4f9; border-radius: 6px; font-weight: 700; padding: 2px 6px;  
  }  
  .hitmark { color: #22c55e; font-weight: 800; font-size: 15px; }  
  
  .badge {  
    display: inline-block; padding: 3px 10px; border-radius: 999px;  
    font-size: 11px; font-weight: 700; white-space: nowrap;  
  }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.n { background: #fff7ed; color: #c2410c; }  
  .badge.b { background: var(--accent-soft); color: var(--accent); }  
  .badge.p { background: var(--accent); color: #fafafa; }  
  .badge.o { background: #f1f4f9; color: var(--muted); }  
  
  .empty { padding: 28px 0; text-align: center; }  
  .muted { color: var(--muted); }  
</style>  