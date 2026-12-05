<script>  
  import { onMount } from 'svelte'  
  import { ListRules, SaveRules, ValidateRule } from '../../wailsjs/go/main/App'
  
  let rules = $state([])  
  let testText = $state('')  
  let search = $state('')  
  let editing = $state(null)
  let formErr = $state('')
  let saving = $state(false)
  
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

  function newRule() {
    editing = {
      id: '', pattern: '', is_regex: false, type: 'text',
      case_sensitive: false, score: 10, case: 'MAT', requires: '', exclude: []
    }
    formErr = ''
  }

  function editRule(r) {
    editing = { ...r, exclude: [...(r.exclude || [])] }
    formErr = ''
  }

  async function persist() {
    saving = true
    formErr = ''
    try {
      await SaveRules(rules)
    } catch (e) {
      formErr = String(e)
    } finally {
      saving = false
    }
  }

  function delRule(id) {
    rules = rules.filter(r => r.id !== id)
    persist()
  }

  async function saveEdit() {
    formErr = await ValidateRule(editing)
    if (formErr) return
    const i = rules.findIndex(r => r.id === editing.id)
    if (i >= 0) rules[i] = editing
    else rules = [...rules, editing]
    editing = null
    persist()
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
      <button class="btn primary" onclick={newRule}>+ Thêm rule</button>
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
                <td class="ops">
                  {#if testRule(r)}<span class="hitmark">✓</span>{/if}
                  <button class="lnk" onclick={() => editRule(r)}>Sửa</button>
                  <button class="lnk danger" onclick={() => delRule(r.id)}>Xóa</button>
                </td>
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

{#if editing}
  <div class="overlay" role="presentation">
    <div class="modal" role="dialog" aria-modal="true" tabindex="-1">
      <h3>{rules.some(r => r.id === editing.id) ? 'Sửa' : 'Thêm'} rule</h3>
      <label>ID <input type="text" bind:value={editing.id} /></label>
      <label>Pattern <input type="text" bind:value={editing.pattern} /></label>
      <div class="row">
        <label>Điểm <input type="number" bind:value={editing.score} /></label>
        <label>Độ mật
          <select bind:value={editing.case}>
            <option value="MAT">MẬT</option>
            <option value="TOI_MAT">TỐI MẬT</option>
            <option value="TUYET_MAT">TUYỆT MẬT</option>
            <option value="NGHI_NGO">NGHI NGỜ</option>
          </select>
        </label>
      </div>
      <div class="row checks">
        <label><input type="checkbox" bind:checked={editing.is_regex} /> Regex</label>
        <label><input type="checkbox" bind:checked={editing.case_sensitive} /> Phân biệt hoa thường</label>
        <label><input type="checkbox" checked={editing.requires === 'ocr'} onchange={(e) => editing.requires = e.target.checked ? 'ocr' : ''} /> Chỉ OCR</label>
      </div>
      <label>Exclude (phân cách bởi dấu ;)
        <input type="text" value={(editing.exclude || []).join('; ')}
          oninput={(e) => editing.exclude = e.target.value.split(';').map(s => s.trim()).filter(Boolean)} />
      </label>
      {#if formErr}<p class="err">{formErr}</p>{/if}
      <div class="actions">
        <button class="btn ghost" onclick={() => editing = null}>Hủy</button>
        <button class="btn primary" onclick={saveEdit} disabled={saving}>Lưu</button>
      </div>
    </div>
  </div>
{/if}
  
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

  .ops { white-space: nowrap; }
  .lnk { background: none; color: var(--accent); font-size: 12px; font-weight: 600; padding: 2px 6px; }
  .lnk.danger { color: var(--red); }
  .overlay { position: fixed; inset: 0; background: rgba(15,23,42,.4); display: flex; align-items: center; justify-content: center; z-index: 50; }
  .modal { background: var(--card); border-radius: 14px; padding: 22px; width: 440px; display: flex; flex-direction: column; gap: 12px; }
  .modal h3 { margin: 0; font-size: 16px; }
  .modal label { display: flex; flex-direction: column; gap: 4px; font-size: 12px; font-weight: 600; color: var(--muted); }
  .modal input[type="text"], .modal input[type="number"], .modal select { padding: 8px; border: 1px solid var(--border); border-radius: 8px; }
  .modal .row { display: flex; gap: 12px; }
  .modal .row label { flex: 1; }
  .modal .checks { flex-direction: row; }
  .modal .checks label { flex-direction: row; align-items: center; gap: 6px; }
  .err { color: var(--red); font-size: 12px; margin: 0; }
  .actions { display: flex; justify-content: flex-end; gap: 8px; }
  .actions .btn { width: auto; }
  .actions .btn.ghost { width: auto; margin-top: 0; padding: 8px 14px; }
</style>  