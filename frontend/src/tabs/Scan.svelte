<script>  
  import { onMount } from 'svelte'  
  import { ListDrives, DeepAvailable, StartScan, CancelScan, PickDirectory, GetResults, OpenPath } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let { ondone } = $props()  
  
  let drives = $state([])  
  let selected = $state([])  
  let deepOk = $state(false)  
  let scanning = $state(false)  
  let progress = $state({ total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0 })  
  let elapsed = $state(0)  
  let lastDuration = $state(null)  
  let timer = null  
  
  // ---- kết quả (gộp từ Results.svelte) ----  
  let findings = $state([])  
  let errors = $state([])  
  let filter = $state('')  
  
  let pct = $derived.by(() => {  
    const deepTotal = progress.deep_total || 0  
    const work = progress.total + deepTotal  
    const done = progress.scanned + (deepTotal - progress.deep_queue)  
    return work ? Math.min(100, Math.round((done / work) * 100)) : 0  
  })  
  
  let driveLabels = $derived(Object.fromEntries(drives.map(d => [d.path, d.label])))  
  
  let filtered = $derived(  
    filter  
      ? findings.filter(f => f.path.toLowerCase().includes(filter.toLowerCase()))  
      : findings  
  )  
  
  function fmtDur(s) {  
    if (s == null) return '-'  
    const m = Math.floor(s / 60), r = Math.floor(s % 60)  
    return m ? `${m} phút ${r} giây` : `${r} giây`  
  }  
  function fmtSize(b) {  
    if (b == null) return '-'  
    if (b < 1024) return b + ' B'  
    if (b < 1048576) return (b / 1024).toFixed(1) + ' KB'  
    return (b / 1048576).toFixed(1) + ' MB'  
  }  
  function fmtTime(t) {  
    if (!t) return '-'  
    return new Date(t * 1000).toLocaleString('vi-VN')  
  }  
  function caseLabel(c) {  
    return { TUYET_MAT: 'TUYỆT MẬT', TOI_MAT: 'TỐI MẬT', MAT: 'MẬT', NGHI_NGO: 'NGHI NGỜ' }[c] || c  
  }  
  function typeLabel(t) {  
    return t === 'stamp' ? 'Con dấu' : 'Văn bản'  
  }  
  
  async function loadResults() {  
    const r = await GetResults()  
    findings = r.findings || []  
    errors = r.errors || []  
  }  
  
  onMount(async () => {  
    drives = (await ListDrives()) || []  
    deepOk = await DeepAvailable()  
    loadResults()  
    EventsOn('scan:progress', p => (progress = p))  
    EventsOn('scan:done', () => {  
      scanning = false  
      clearInterval(timer)  
      lastDuration = elapsed  
      loadResults()          // reload kết quả ngay trong tab  
      ondone?.()  
    })  
  })  
  
  function toggleDrive(d) {  
    selected = selected.includes(d) ? selected.filter(x => x !== d) : [...selected, d]  
  }  
  async function pickDir() {  
    const p = await PickDirectory()  
    if (p && !selected.includes(p)) selected = [...selected, p]  
  }  
  async function start() {  
    if (!selected.length || scanning) return  
    scanning = true  
    elapsed = 0  
    lastDuration = null  
    progress = { total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0 }  
    timer = setInterval(() => (elapsed += 0.5), 500)  
    await StartScan(selected)  
  }  
  async function cancel() {  
    await CancelScan()  
    scanning = false  
    clearInterval(timer)  
  }  
</script>  
  
<div class="stats">  
  <div class="stat blue"><div class="ic">Σ</div><div><div class="num">{progress.scanned}<span class="dim">/{progress.total + (progress.deep_total || 0)}</span></div><div class="lbl">Đã quét</div></div></div>  
  <div class="stat violet"><div class="ic">!</div><div><div class="num">{progress.findings}</div><div class="lbl">Phát hiện</div></div></div>  
  <div class="stat amber"><div class="ic">◔</div><div><div class="num">{progress.deep_queue}</div><div class="lbl">Hàng chờ sâu</div></div></div>  
  <div class="stat green"><div class="ic">◷</div><div><div class="num">{fmtDur(scanning || elapsed ? elapsed : lastDuration)}</div><div class="lbl">Thời gian</div></div></div>  
</div>  
  
<div class="bar"><div class="fill" style="width:{pct}%"></div></div>  
<div class="barlbl">{pct}% · {progress.scanned}/{progress.total} tệp · quét sâu còn {progress.deep_queue}</div>  
  
<div class="card">  
  <div class="cols">  
    <div>  
      <p class="lbl">Ổ đĩa</p>  
      {#each drives as d}  
        <label class="drv">  
          <input type="checkbox" checked={selected.includes(d.path)} onchange={() => toggleDrive(d.path)} />  
          <span class="mono">{d.path}</span>  
          {#if d.label}<span class="muted">{d.label}</span>{/if}  
        </label>  
      {:else}  
        <p class="muted">Không phát hiện ổ đĩa nào</p>  
      {/each}  
    </div>  
    <div>  
      <p class="lbl">Thư mục</p>  
      <button class="pick" onclick={pickDir}>+ Chọn thư mục…</button>  
      <p class="muted small">  
        Quét sâu (OCR): <b class:ok={deepOk} class:bad={!deepOk}>{deepOk ? 'sẵn sàng' : 'thiếu công cụ'}</b>  
      </p>  
    </div>  
  </div>  
  
  {#if selected.length}  
    <div class="chips">  
      {#each selected as s}  
        <span class="chip">  
          <span class="mono">{s}</span>  
          <button onclick={() => (selected = selected.filter(x => x !== s))}>×</button>  
        </span>  
      {/each}  
    </div>  
  {/if}  
  
  <div class="actions">  
    {#if scanning}  
      <button class="danger" onclick={cancel}>Dừng quét</button>  
    {:else}  
      <button class="primary" disabled={!selected.length} onclick={start}>Bắt đầu quét</button>  
    {/if}  
  </div>  
</div>  
  
<!-- ===== Kết quả (gộp từ Results.svelte) ===== -->  
<div class="card">  
  <div class="card-head">  
    <h3>Phát hiện ({findings.length})</h3>  
    <div class="actions">  
      <input class="search" placeholder="Lọc theo đường dẫn..." bind:value={filter} />  
      <button class="btn ghost" onclick={loadResults}>Tải lại</button>  
    </div>  
  </div>  
  {#if filtered.length === 0}  
    <p class="empty muted">Không có phát hiện nào.</p>  
  {:else}  
    <div class="tbl">  
      <table>  
        <thead>  
          <tr><th>Đường dẫn</th><th>Độ mật</th><th>Loại</th><th>Điểm</th><th>Quy tắc</th><th>Dung lượng</th><th>Ngày sửa</th><th>SHA256</th></tr>  
        </thead>  
        <tbody>  
          {#each filtered as f}  
            <tr>  
              <td class="path"><a href={"#"} title="Mở file" onclick={(e) => { e.preventDefault(); OpenPath(f.path) }}>{f.path}</a></td>  
              <td><span class="badge {f.case === 'TUYET_MAT' ? 'r' : f.case === 'NGHI_NGO' ? 'n' : 'y'}">{caseLabel(f.case)}</span></td>  
              <td><span class="badge {f.marker_type === 'stamp' ? 'p' : 'b'}">{typeLabel(f.marker_type)}</span></td>  
              <td class="score">{f.score}</td>  
              <td class="mono">{f.matched_rules}</td>  
              <td class="mono">{fmtSize(f.size)}</td>  
              <td class="mono">{fmtTime(f.mod_time)}</td>  
              <td class="mono muted">{(f.sha256 || '').slice(0, 12)}…</td>  
            </tr>  
          {/each}  
        </tbody>  
      </table>  
    </div>  
  {/if}  
</div>  
  
{#if errors.length > 0}  
  <div class="card err-card">  
    <h3>Lỗi ({errors.length})</h3>  
    <div class="tbl">  
      <table>  
        <thead><tr><th>Đường dẫn</th><th>Mã lỗi</th></tr></thead>  
        <tbody>  
          {#each errors as e}  
            <tr>  
              <td class="path"><a href={"#"} onclick={(ev) => { ev.preventDefault(); OpenPath(e.path) }}>{e.path}</a></td>  
              <td><span class="badge o">{e.code}</span></td>  
            </tr>  
          {/each}  
        </tbody>  
      </table>  
    </div>  
  </div>  
{/if}  

<style>  
  .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 16px; }  
  .stat {  
    background: var(--card); border: 1px solid var(--card-border);  
    border-radius: 14px; padding: 16px 18px; box-shadow: var(--shadow);  
    display: flex; align-items: center; gap: 14px;  
  }  
  .stat .ic {  
    width: 42px; height: 42px; border-radius: 11px; flex-shrink: 0;  
    display: flex; align-items: center; justify-content: center;  
    font-size: 18px; font-weight: 800;  
  }  
  .stat .num { font-size: 22px; font-weight: 800; font-variant-numeric: tabular-nums; }  
  .stat .num .dim { font-size: 13px; color: var(--muted); font-weight: 600; }  
  .stat .lbl { font-size: 11px; color: var(--muted); margin-top: 2px; }  
  .stat.blue .ic { background: var(--accent-soft); color: var(--accent); }  
  .stat.violet .ic { background: var(--violet-soft); color: var(--violet); }  
  .stat.amber .ic { background: var(--amber-soft); color: var(--amber); }  
  .stat.green .ic { background: var(--green-soft); color: var(--green); }  
  
  .cols { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }  
  .drv { display: flex; align-items: center; gap: 10px; padding: 9px 10px; border-radius: 9px; cursor: pointer; font-size: 13px; }  
  .drv:hover { background: #f8fafc; }  
  .drv input { accent-color: var(--accent); width: 15px; height: 15px; }  
  .pick {  
    width: 100%; padding: 10px; margin-top: 6px;  
    background: var(--accent-soft); color: var(--accent);  
    font-size: 13px; font-weight: 600;  
  }  
  .pick:hover { background: #e2e5ff; }  
  .chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }  
  .chip {  
    display: inline-flex; align-items: center; gap: 6px;  
    background: #f1f4f9; border: 1px solid var(--card-border);  
    border-radius: 999px; padding: 4px 10px; font-size: 12px;  
  }  
  .chip button { background: none; color: var(--muted); font-size: 13px; padding: 0; }  
  .chip button:hover { color: var(--red); }  
  .muted { color: var(--muted); font-size: 12px; }  
  .mono { font-family: ui-monospace, monospace; font-size: 12px; }  
  
  .bar { height: 8px; background: #eef1f6; border-radius: 99px; margin-top: 18px; overflow: hidden; }  
  .fill { height: 100%; background: linear-gradient(90deg, var(--accent), var(--violet)); border-radius: 99px; transition: width 0.3s; }  
  .barlbl { display: flex; justify-content: space-between; font-size: 12px; color: var(--muted); margin: 8px 0 14px; }  
  
  .primary {  
    width: 100%; padding: 13px; background: var(--accent); color: #fff;  
    font-size: 15px; font-weight: 700; box-shadow: 0 4px 12px rgba(79,70,229,0.3);  
  }  
  .primary:hover:not(:disabled) { background: #4338ca; }  
  .primary:disabled { background: #d0d5dd; box-shadow: none; cursor: not-allowed; }  
  .danger {  
    width: 100%; padding: 13px; background: var(--red-soft); color: var(--red);  
    font-size: 15px; font-weight: 700; border: 1px solid #fecdca;  
  }  
  .danger:hover { background: #fddcda; }  
  
  /* ---- styles cho phần kết quả (từ Results.svelte) ---- */  
  .card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }  
  .card-head h3 { font-size: 14px; font-weight: 700; }  
  .actions { display: flex; gap: 8px; align-items: center; }  
  .search {  
    padding: 8px 12px; border: 1px solid var(--card-border); border-radius: 9px;  
    font-size: 13px; width: 220px; background: #fff;  
  }  
  .btn.ghost {  
    padding: 8px 14px; background: #f1f4f9; border: 1px solid var(--card-border);  
    border-radius: 9px; font-size: 13px; font-weight: 600; cursor: pointer;  
  }  
  .btn.ghost:hover { background: #e8ecf3; }  
  .tbl { overflow-x: auto; }  
  table { width: 100%; border-collapse: collapse; font-size: 12px; }  
  th {  
    text-align: left; padding: 8px 10px; color: var(--muted);  
    font-weight: 600; border-bottom: 1px solid var(--card-border); white-space: nowrap;  
  }  
  td { padding: 8px 10px; border-bottom: 1px solid #f1f4f9; vertical-align: top; }  
  td.path { max-width: 320px; word-break: break-all; }  
  td.path a { color: var(--accent); text-decoration: none; }  
  td.path a:hover { text-decoration: underline; }  
  td.score { font-weight: 700; font-variant-numeric: tabular-nums; }  
  .badge {  
    display: inline-block; padding: 2px 8px; border-radius: 999px;  
    font-size: 11px; font-weight: 700; white-space: nowrap;  
  }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.n { background: #fff7ed; color: #c2410c; }  
  .badge.b { background: var(--accent-soft); color: var(--accent); }  
  .badge.p { background: var(--violet-soft); color: var(--violet); }  
  .badge.o { background: #f1f4f9; color: var(--muted); }  
  .empty { padding: 18px 0; text-align: center; }  
  .err-card h3 { font-size: 14px; font-weight: 700; margin-bottom: 10px; }  
</style>  