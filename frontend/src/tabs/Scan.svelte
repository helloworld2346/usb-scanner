<script>  
  import { onMount } from 'svelte'  
  import { ListDrives, DeepAvailable, StartScan, CancelScan, PickDirectory, GetResults, OpenPath } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let { ondone } = $props()  
  
  let drives = $state([])  
  let selected = $state([])  
  let deepOk = $state(false)  
  let scanning = $state(false)  
  let progress = $state({ total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0, collecting: false })  
  let elapsed = $state(0)  
  let lastDuration = $state(null)  
  let timer = null  
  
  let findings = $state([])  
  let errors = $state([])  
  let filter = $state('')  
  
  let collecting = $derived(scanning && (progress.collecting || progress.total === 0))  
  
  let pct = $derived.by(() => {  
    if (collecting) return 0  
    const deepTotal = progress.deep_total || 0  
    const work = progress.total + deepTotal  
    const done = progress.scanned + (deepTotal - progress.deep_queue)  
    return work ? Math.min(100, Math.round((done / work) * 100)) : 0  
  })  
  
  let filtered = $derived(  
    filter ? findings.filter(f => f.path.toLowerCase().includes(filter.toLowerCase())) : findings  
  )  
  
  function fmtDur(s) {  
    if (s == null) return '-'  
    const m = Math.floor(s / 60), r = Math.floor(s % 60)  
    return m ? `${m}m ${r}s` : `${r}s`  
  }  
  function fmtSize(b) {  
    if (b == null) return '-'  
    if (b < 1024) return b + ' B'  
    if (b < 1048576) return (b / 1024).toFixed(1) + ' KB'  
    return (b / 1048576).toFixed(1) + ' MB'  
  }  
  function fmtTime(t) {  
    return t ? new Date(t * 1000).toLocaleString('vi-VN') : '-'  
  }  
  function caseLabel(c) {  
    return { TUYET_MAT: 'TUYỆT MẬT', TOI_MAT: 'TỐI MẬT', MAT: 'MẬT', NGHI_NGO: 'NGHI NGỜ' }[c] || c  
  }  
  function fileName(p) { return p.split(/[\\/]/).pop() }  
  function dirName(p) { return p.split(/[\\/]/).slice(0, -1).join('/') }  
  
  async function loadResults() {  
    const r = await GetResults()  
    findings = r.findings || []  
    errors = r.errors || []  
  }  
  
  onMount(async () => {  
    drives = (await ListDrives()) || []  
    deepOk = await DeepAvailable()  
    loadResults()  
    EventsOn('scan:progress', p => {  
      // reload bảng live khi có finding mới  
      if ((p.findings || 0) !== findings.length) loadResults()  
      progress = p  
    })  
    EventsOn('scan:done', () => {  
      scanning = false  
      clearInterval(timer)  
      lastDuration = elapsed  
      loadResults()  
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
    findings = []  
    errors = []  
    progress = { total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0, collecting: true }  
    timer = setInterval(() => (elapsed += 0.5), 500)  
    await StartScan(selected)  
  }  
  async function cancel() {  
    await CancelScan()  
    scanning = false  
    clearInterval(timer)  
  }  
</script>  
  
<!-- ===== Stats ===== -->  
<div class="stats">  
  <div class="stat">  
    <div class="ic blue">Σ</div>  
    <div><div class="num">{progress.scanned}<span class="dim">/{progress.total + (progress.deep_total || 0)}</span></div><div class="lbl">Đã quét</div></div>  
  </div>  
  <div class="stat" class:alert={progress.findings > 0}>  
    <div class="ic violet">!</div>  
    <div><div class="num">{progress.findings}</div><div class="lbl">Phát hiện</div></div>  
  </div>  
  <div class="stat">  
    <div class="ic amber">◔</div>  
    <div><div class="num">{progress.deep_queue}</div><div class="lbl">Hàng chờ sâu</div></div>  
  </div>  
  <div class="stat">  
    <div class="ic green">◷</div>  
    <div><div class="num">{fmtDur(scanning || elapsed ? elapsed : lastDuration)}</div><div class="lbl">Thời gian</div></div>  
  </div>  
</div>  
  
<!-- ===== Progress ===== -->  
<div class="progress-wrap" class:active={scanning} class:indeterminate={collecting}>  
  <div class="bar"><div class="fill" style="width:{collecting ? 100 : pct}%"></div></div>  
  <div class="barlbl">  
    <span>  
      {#if collecting}  
        Đang thu thập file…  
      {:else}  
        {pct}% · {progress.scanned}/{progress.total} tệp · quét sâu còn {progress.deep_queue}  
      {/if}  
    </span>  
    {#if scanning}<span class="pulse">● đang quét</span>{/if}  
  </div>  
</div>  
  
<!-- ===== Scan config ===== -->  
<div class="card">  
  <div class="cols">  
    <div>  
      <p class="sect">Ổ đĩa</p>  
      <div class="drv-list">  
        {#each drives as d}  
          <label class="drv" class:sel={selected.includes(d.path)}>  
            <input type="checkbox" checked={selected.includes(d.path)} onchange={() => toggleDrive(d.path)} />  
            <span class="mono">{d.path}</span>  
            {#if d.label}<span class="tag">{d.label}</span>{/if}  
          </label>  
        {:else}  
          <p class="muted">Không phát hiện ổ đĩa nào</p>  
        {/each}  
      </div>  
    </div>  
    <div>  
      <p class="sect">Thư mục</p>  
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
  
<!-- ===== Findings ===== -->  
<div class="card">  
  <div class="card-head">  
    <h3>Phát hiện <span class="count" class:has={findings.length}>{findings.length}</span></h3>  
    <div class="actions">  
      <input class="search" placeholder="Lọc theo đường dẫn…" bind:value={filter} />  
      <button class="ghost" onclick={loadResults}>Tải lại</button>  
    </div>  
  </div>  
  
  {#if filtered.length === 0}  
    <p class="empty muted">{scanning ? 'Đang quét — phát hiện sẽ hiện ngay khi có…' : 'Không có phát hiện nào.'}</p>  
  {:else}  
    <div class="tbl">  
      <table>  
        <thead>  
          <tr><th>Tệp</th><th>Độ mật</th><th>Loại</th><th>Điểm</th><th>Quy tắc</th><th>Dung lượng</th><th>Ngày sửa</th></tr>  
        </thead>  
        <tbody>  
          {#each filtered as f}  
            <tr>  
              <td class="path">  
                <a href={"#"} title={f.path} onclick={(e) => { e.preventDefault(); OpenPath(f.path) }}>  
                  <div class="fname">{fileName(f.path)}</div>  
                  <div class="fdir">{dirName(f.path)}</div>  
                </a>  
              </td>  
              <td><span class="badge {f.case === 'TUYET_MAT' ? 'r' : f.case === 'NGHI_NGO' ? 'n' : 'y'}">{caseLabel(f.case)}</span></td>  
              <td><span class="badge {f.marker_type === 'stamp' ? 'p' : 'b'}">{f.marker_type === 'stamp' ? 'Con dấu' : 'Văn bản'}</span></td>  
              <td class="score">{f.score}</td>  
              <td class="mono">{f.matched_rules}</td>  
              <td class="mono">{fmtSize(f.size)}</td>  
              <td class="mono">{fmtTime(f.mod_time)}</td>  
            </tr>  
          {/each}  
        </tbody>  
      </table>  
    </div>  
  {/if}  
</div>  
  
{#if errors.length > 0}  
  <details class="card err-card">  
    <summary>Lỗi ({errors.length})</summary>  
    <div class="tbl">  
      <table>  
        <tbody>  
          {#each errors as e}  
            <tr><td class="path mono">{e.path}</td><td><span class="badge o">{e.code}</span></td></tr>  
          {/each}  
        </tbody>  
      </table>  
    </div>  
  </details>  
{/if}  
  
<style>  
  /* ===== Stats ===== */  
  .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 18px; }  
  .stat {  
    background: var(--card); border: 1px solid var(--card-border);  
    border-radius: 16px; padding: 18px; box-shadow: var(--shadow);  
    display: flex; align-items: center; gap: 14px;  
    transition: border-color .2s, box-shadow .2s;  
  }  
  .stat.alert { border-color: #f3b8c3; box-shadow: 0 0 0 3px var(--red-soft); }  
  .ic {  
    width: 44px; height: 44px; border-radius: 12px; flex-shrink: 0;  
    display: flex; align-items: center; justify-content: center;  
    font-size: 18px; font-weight: 800;  
  }  
  .ic.blue { background: var(--accent-soft); color: var(--accent); }  
  .ic.violet { background: var(--violet-soft); color: var(--violet); }  
  .ic.amber { background: var(--amber-soft); color: var(--amber); }  
  .ic.green { background: var(--green-soft); color: var(--green); }  
  .num { font-size: 24px; font-weight: 800; font-variant-numeric: tabular-nums; letter-spacing: -0.5px; }  
  .num .dim { font-size: 13px; color: var(--muted); font-weight: 600; }  
  .lbl { font-size: 11px; color: var(--muted); margin-top: 2px; text-transform: uppercase; letter-spacing: .4px; }  
  
  /* ===== Progress ===== */  
  .progress-wrap { margin-bottom: 18px; }  
  .bar { height: 10px; background: #e9edf4; border-radius: 99px; overflow: hidden; }  
  .fill {  
    height: 100%; border-radius: 99px;  
    background: linear-gradient(90deg, var(--accent), var(--violet));  
    transition: width .35s ease;  
  }  
  .progress-wrap.active .fill { background-size: 200% 100%; animation: slide 1.2s linear infinite; }  
  .progress-wrap.indeterminate .fill { animation: indet 1.1s ease-in-out infinite; }  
  @keyframes slide { to { background-position: -200% 0; } }  
  @keyframes indet {  
    0%   { transform: translateX(-100%); }  
    100% { transform: translateX(100%); }  
  }  
  .barlbl { display: flex; justify-content: space-between; font-size: 12px; color: var(--muted); margin-top: 8px; }  
  .pulse { color: var(--accent); font-weight: 600; animation: blink 1.4s ease infinite; }  
  @keyframes blink { 50% { opacity: .4; } }  
  
  /* ===== Cards ===== */  
  .sect { font-size: 12px; font-weight: 700; color: var(--muted); text-transform: uppercase; letter-spacing: .5px; margin-bottom: 8px; }  
  .cols { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }  
  .drv-list { display: flex; flex-direction: column; gap: 4px; max-height: 180px; overflow-y: auto; }  
  .drv {  
    display: flex; align-items: center; gap: 10px; padding: 9px 12px;  
    border-radius: 10px; border: 1px solid transparent; cursor: pointer; font-size: 13px;  
    transition: background .15s, border-color .15s;  
  }  
  .drv:hover { background: #f6f8fc; }  
  .drv.sel { background: var(--accent-soft); border-color: #c7cbf5; }  
  .drv input { accent-color: var(--accent); width: 15px; height: 15px; }  
  .tag { margin-left: auto; font-size: 11px; color: var(--muted); background: #eef1f6; padding: 2px 8px; border-radius: 99px; }  
  .pick {  
    width: 100%; padding: 11px; margin-top: 4px;  
    background: var(--accent-soft); color: var(--accent);  
    font-size: 13px; font-weight: 600; border-radius: 10px;  
  }  
  .pick:hover { background: #e2e5ff; }  
  .chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 12px; }  
  .chip {  
    display: inline-flex; align-items: center; gap: 6px;  
    background: #f1f4f9; border: 1px solid var(--card-border);  
    border-radius: 999px; padding: 4px 10px; font-size: 12px;  
  }  
  .chip button { background: none; color: var(--muted); font-size: 13px; padding: 0; }  
  .chip button:hover { color: var(--red); }  
  .muted { color: var(--muted); font-size: 12px; }  
  .mono { font-family: ui-monospace, monospace; font-size: 12px; }  
  .ok { color: var(--green); } .bad { color: var(--red); }  
  
  .actions { margin-top: 14px; }  
  .primary {  
    width: 100%; padding: 14px; background: linear-gradient(135deg, var(--accent), #6d28d9);  
    color: #fff; font-size: 15px; font-weight: 700; border-radius: 12px;  
    box-shadow: 0 6px 16px rgba(79,70,229,.35); transition: transform .12s, box-shadow .12s;  
  }  
  .primary:hover:not(:disabled) { transform: translateY(-1px); box-shadow: 0 8px 20px rgba(79,70,229,.4); }  
  .primary:disabled { background: #d0d5dd; box-shadow: none; cursor: not-allowed; }  
  .danger {  
    width: 100%; padding: 14px; background: var(--red-soft); color: var(--red);  
    font-size: 15px; font-weight: 700; border: 1px solid #fecdca; border-radius: 12px;  
  }  
  .danger:hover { background: #fddcda; }  
  
  /* ===== Findings ===== */  
  .card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }  
  .card-head h3 { font-size: 15px; font-weight: 700; display: flex; align-items: center; gap: 8px; }  
  .count {  
    min-width: 24px; text-align: center; padding: 2px 8px; border-radius: 99px;  
    background: #eef1f6; color: var(--muted); font-size: 12px;  
  }  
  .count.has { background: var(--red-soft); color: var(--red); }  
  .card-head .actions { margin-top: 0; display: flex; gap: 8px; }  
  .search {  
    padding: 9px 14px; border: 1px solid var(--card-border); border-radius: 10px;  
    font-size: 13px; width: 240px; background: #fff; outline: none; transition: border-color .15s, box-shadow .15s;  
  }  
  .search:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }  
  .ghost {  
    padding: 9px 16px; background: #f1f4f9; border: 1px solid var(--card-border);  
    border-radius: 10px; font-size: 13px; font-weight: 600; cursor: pointer;  
  }  
  .ghost:hover { background: #e8ecf3; }  
  .tbl { overflow-x: auto; }  
  table { width: 100%; border-collapse: collapse; font-size: 12.5px; }  
  th {  
    text-align: left; padding: 10px 12px; color: var(--muted); font-size: 11px;  
    font-weight: 700; text-transform: uppercase; letter-spacing: .4px;  
    border-bottom: 1px solid var(--card-border); white-space: nowrap;  
  }  
  td { padding: 10px 12px; border-bottom: 1px solid #f3f5f9; vertical-align: middle; }  
  tbody tr { transition: background .12s; }  
  tbody tr:hover { background: #f8fafd; }  
  td.path { max-width: 340px; }  
  td.path a { color: inherit; text-decoration: none; }  
  .fname { font-weight: 600; font-size: 13px; color: var(--accent); }  
  .fdir { color: var(--muted); font-size: 11px; font-family: ui-monospace, monospace; word-break: break-all; }  
  td.score { font-weight: 800; font-variant-numeric: tabular-nums; }  
  .badge {  
    display: inline-block; padding: 3px 10px; border-radius: 999px;  
    font-size: 11px; font-weight: 700; white-space: nowrap;  
  }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.n { background: #fff7ed; color: #c2410c; }  
  .badge.b { background: var(--accent-soft); color: var(--accent); }  
  .badge.p { background: var(--violet-soft); color: var(--violet); }  
  .badge.o { background: #f1f4f9; color: var(--muted); }  
  .empty { padding: 28px 0; text-align: center; }  
  .err-card summary { font-size: 14px; font-weight: 700; cursor: pointer; }  
  .err-card .tbl { margin-top: 10px; }  
</style>  