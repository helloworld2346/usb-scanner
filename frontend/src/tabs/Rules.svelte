<script>  
  import { onMount } from 'svelte'  
  import { ListRules, SaveRules, ValidateRule } from '../../wailsjs/go/main/App'
  import NumberInput from '../components/NumberInput.svelte'
  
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
      <button class="btn primary add-rule" type="button" onclick={newRule}>
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true">
          <path d="M10 4v12M4 10h12" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
        Thêm quy tắc
      </button>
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
    <div class="modal" role="dialog" aria-modal="true" aria-labelledby="rule-dialog-title" tabindex="-1">
      <div class="modal-head">
        <div>
          <span class="eyebrow">QUY TẮC PHÁT HIỆN</span>
          <h3 id="rule-dialog-title">{rules.some(r => r.id === editing.id) ? 'Chỉnh sửa quy tắc' : 'Thêm quy tắc mới'}</h3>
          <p>Thiết lập mẫu nội dung và mức độ để nhận diện.</p>
        </div>
        <button class="close" type="button" aria-label="Đóng" onclick={() => editing = null}>×</button>
      </div>

      <div class="form-grid">
        <label class="field">Mã quy tắc
          <input type="text" bind:value={editing.id} placeholder="VD: stamp_secret" />
        </label>
        <label class="field">Loại quy tắc
          <select bind:value={editing.type}>
            <option value="text">Văn bản</option>
            <option value="stamp">Dấu / con dấu</option>
          </select>
        </label>
        <label class="field full">Pattern
          <input type="text" bind:value={editing.pattern} placeholder="Nhập từ khoá hoặc biểu thức cần tìm" />
        </label>
        <label class="field">Điểm
          <NumberInput bind:value={editing.score} label="Điểm quy tắc" />
        </label>
        <label class="field">Mức độ
          <select bind:value={editing.case}>
            <option value="MAT">Mật</option>
            <option value="TOI_MAT">Tối mật</option>
            <option value="TUYET_MAT">Tuyệt mật</option>
            <option value="NGHI_NGO">Nghi ngờ</option>
          </select>
        </label>
        <label class="field full">Từ loại trừ <span class="optional">Không bắt buộc</span>
          <input type="text" value={(editing.exclude || []).join('; ')}
            placeholder="Các từ ngăn nhận diện nhầm, phân cách bằng dấu chấm phẩy"
            oninput={(e) => editing.exclude = e.target.value.split(';').map(s => s.trim()).filter(Boolean)} />
        </label>
      </div>

      <div class="rule-options">
        <label class="option">
          <input type="checkbox" bind:checked={editing.is_regex} />
          <span><strong>Biểu thức chính quy</strong><small>Diễn giải pattern như regex.</small></span>
        </label>
        <label class="option">
          <input type="checkbox" bind:checked={editing.case_sensitive} />
          <span><strong>Phân biệt hoa thường</strong><small>Chỉ khớp đúng kiểu chữ.</small></span>
        </label>
        <label class="option">
          <input type="checkbox" checked={editing.requires === 'ocr'} onchange={(e) => editing.requires = e.target.checked ? 'ocr' : ''} />
          <span><strong>Chỉ áp dụng cho OCR</strong><small>Bỏ qua văn bản trích xuất trực tiếp.</small></span>
        </label>
      </div>

      {#if formErr}<p class="err" role="alert">{formErr}</p>{/if}
      <div class="modal-footer">
        <button class="btn ghost" type="button" onclick={() => editing = null}>Hủy</button>
        <button class="btn primary" type="button" onclick={saveEdit} disabled={saving}>
          {saving ? 'Đang lưu…' : 'Lưu quy tắc'}
        </button>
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
  .add-rule {
    display: inline-flex; height: 38px; flex: 0 0 auto; align-items: center; justify-content: center; gap: 7px;
    padding: 0 14px; border-radius: 9px; background: var(--accent); color: #fff;
    font-size: 12px; font-weight: 700; box-shadow: 0 2px 4px rgba(15,23,42,.12);
  }
  .add-rule:hover { background: var(--accent-hover); transform: translateY(-1px); }
  .add-rule svg { width: 16px; height: 16px; }
  .overlay { position: fixed; inset: 0; background: rgba(15,23,42,.48); backdrop-filter: blur(3px); display: flex; align-items: center; justify-content: center; padding: 20px; z-index: 50; }
  .modal { width: min(100%, 620px); max-height: min(90vh, 760px); overflow-y: auto; background: var(--card); border: 1px solid var(--border); border-radius: 16px; padding: 24px; box-shadow: 0 24px 70px rgba(15,23,42,.22); display: flex; flex-direction: column; gap: 20px; }
  .modal-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; }
  .eyebrow { color: var(--muted); font-size: 10px; font-weight: 800; letter-spacing: .9px; }
  .modal h3 { margin: 5px 0 4px; color: var(--text); font-size: 19px; font-weight: 800; }
  .modal-head p { margin: 0; color: var(--muted); font-size: 12px; }
  .close { width: 32px; height: 32px; flex: 0 0 32px; background: #f1f5f9; color: var(--muted); font-size: 22px; line-height: 1; }
  .close:hover { background: var(--accent-soft); color: var(--text); }
  .form-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
  .field { display: flex; min-width: 0; flex-direction: column; gap: 7px; color: var(--text); font-size: 12px; font-weight: 700; }
  .field.full { grid-column: 1 / -1; }
  .field input[type="text"], .field select { width: 100%; height: 42px; padding: 0 12px; border: 1px solid var(--border); border-radius: 9px; background: #f8fafc; color: var(--text); font: inherit; font-size: 13px; font-weight: 400; outline: none; transition: border-color .15s, box-shadow .15s; }
  .field input[type="text"]:focus, .field select:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
  .field input::placeholder { color: #94a3b8; font-weight: 400; }
  .optional { color: var(--muted); font-size: 10px; font-weight: 500; }
  .rule-options { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 9px; }
  .option { display: flex; align-items: flex-start; gap: 9px; min-width: 0; padding: 11px; border: 1px solid var(--border); border-radius: 10px; background: #fff; cursor: pointer; }
  .option input { width: 15px; height: 15px; flex: 0 0 15px; margin: 1px 0 0; accent-color: var(--accent); }
  .option span { display: flex; flex-direction: column; gap: 4px; }
  .option strong { color: var(--text); font-size: 11px; line-height: 1.3; }
  .option small { color: var(--muted); font-size: 10px; line-height: 1.35; }
  .err { margin: -6px 0 0; color: var(--red); font-size: 12px; }
  .modal-footer { display: flex; justify-content: flex-end; gap: 9px; padding-top: 16px; border-top: 1px solid var(--border); }
  .modal-footer .btn { width: auto; height: 40px; padding: 0 16px; font-size: 12px; font-weight: 700; }
  .modal-footer .btn.primary { background: var(--accent); color: #fff; }
  .modal-footer .btn.primary:hover:not(:disabled) { background: var(--accent-hover); }
  .modal-footer .btn.ghost { background: #fff; border: 1px solid var(--border); color: var(--text); }
  .modal-footer .btn.ghost:hover { border-color: #cbd5e1; background: #f8fafc; }
  @media (max-width: 600px) {
    .modal { padding: 18px; }
    .rule-options { grid-template-columns: 1fr; }
    .card-head { flex-wrap: wrap; }
    .card-head .search { flex: 1 1 100%; max-width: none; }
    .card-head .count { margin-left: 0; }
    .add-rule { margin-left: auto; }
  }
  @media (max-width: 420px) {
    .form-grid { grid-template-columns: 1fr; }
    .field.full { grid-column: auto; }
  }
</style>  