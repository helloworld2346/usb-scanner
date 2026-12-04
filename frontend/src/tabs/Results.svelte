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
  
  let testResults = $derived(testText ? rules.filter(testRule).map(r => r.id) : [])  
  let filtered = $derived(  
    search  
      ? rules.filter(r =>  
          r.id.toLowerCase().includes(search.toLowerCase()) ||  
          r.pattern.toLowerCase().includes(search.toLowerCase()))  
      : rules  
  )  
</script>  
  
<div class="card">  
  <div class="card-head">  
    <h3>Quy tắc <span class="count">{rules.length}</span></h3>  
    <input class="search" bind:value={search} placeholder="Tìm rule..." />  
  </div>  
  
  <div class="tester">  
    <textarea bind:value={testText} rows="3" placeholder="Nhập text để test rule — các rule match sẽ highlight bên dưới..."></textarea>  
    {#if testText}  
      <p class="test-res">  
        {#if testResults.length}  
          <span class="badge r">{testResults.length} match</span>  
          <span class="mono">{testResults.join(', ')}</span>  
        {:else}  
          <span class="muted">Không có rule nào match</span>  
        {/if}  
      </p>  
    {/if}  
  </div>  
  
  <table>  
    <thead>  
      <tr><th>ID</th><th>Pattern</th><th>Type</th><th>Case</th><th>Score</th><th>Requires</th><th>Exclude</th><th></th></tr>  
    </thead>  
    <tbody>  
      {#each filtered as r}  
        <tr class:hit={testResults.includes(r.id)}>  
          <td class="mono id">{r.id}</td>  
          <td class="mono pat">{r.pattern}</td>  
          <td><span class="badge {r.is_regex ? 'p' : 'b'}">{r.is_regex ? 'regex' : 'text'}</span></td>  
          <td><span class="badge {r.case === 'MAT' ? 'r' : r.case === 'NGHI_NGO' ? 'y' : 'o'}">{r.case}</span></td>  
          <td class="score">{r.score}</td>  
          <td class="mono muted">{r.requires || '—'}</td>  
          <td class="mono muted">{(r.exclude || []).join(', ') || '—'}</td>  
          <td class="hitmark">{testResults.includes(r.id) ? '✓' : ''}</td>  
        </tr>  
      {:else}  
        <tr><td colspan="8" class="empty muted">Không có rule nào</td></tr>  
      {/each}  
    </tbody>  
  </table>  
</div>  
  
<style>  
  .card {  
    background: var(--card); border: 1px solid var(--card-border);  
    border-radius: 14px; padding: 18px 20px; box-shadow: var(--shadow);  
  }  
  .card-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px; }  
  .card-head h3 { font-size: 15px; font-weight: 700; }  
  .count {  
    display: inline-block; margin-left: 6px; padding: 1px 9px; border-radius: 999px;  
    background: var(--accent-soft); color: var(--accent); font-size: 12px;  
  }  
  .search {  
    padding: 8px 12px; border: 1px solid var(--card-border); border-radius: 8px;  
    font-size: 13px; width: 220px; outline: none;  
  }  
  .search:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }  
  
  .tester { margin-bottom: 16px; }  
  textarea {  
    width: 100%; padding: 10px 12px; border: 1px solid var(--card-border);  
    border-radius: 10px; font-size: 13px; font-family: inherit; resize: vertical;  
    outline: none; box-sizing: border-box;  
  }  
  textarea:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }  
  .test-res { display: flex; align-items: center; gap: 10px; margin-top: 8px; font-size: 13px; }  
  
  table { width: 100%; border-collapse: collapse; }  
  th {  
    text-align: left; font-size: 11px; font-weight: 700; text-transform: uppercase;  
    letter-spacing: 0.4px; color: var(--muted); padding: 8px 10px;  
    border-bottom: 1px solid var(--card-border);  
  }  
  td { padding: 9px 10px; font-size: 13px; border-bottom: 1px solid #f1f4f9; }  
  tr:hover td { background: #fafbfd; }  
  tr.hit td { background: #f0fdf4; }  
  tr.hit td.id { box-shadow: inset 3px 0 0 #22c55e; }  
  
  .mono { font-family: ui-monospace, monospace; font-size: 12px; }  
  .pat { word-break: break-all; max-width: 320px; }  
  .score { font-weight: 700; }  
  .hitmark { color: #22c55e; font-weight: 700; }  
  .muted { color: var(--muted); }  
  .empty { padding: 20px 0; text-align: center; }  
  
  .badge {  
    display: inline-block; padding: 2px 8px; border-radius: 999px;  
    font-size: 11px; font-weight: 700; white-space: nowrap;  
  }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.b { background: var(--accent-soft); color: var(--accent); }  
  .badge.p { background: var(--violet-soft); color: var(--violet); }  
  .badge.o { background: #f1f4f9; color: var(--muted); }  
</style>  