<script>  
  import { onMount } from 'svelte'  
  import { ListDrives, DeepAvailable, GetConfig, StartScan, CancelScan, PickDirectory, GetResults, OpenPath, ExportReport } from '../../wailsjs/go/main/App'
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  const extensionGroups = [
    {
      label: 'Tài liệu',
      extensions: [
        { value: 'pdf', label: 'PDF' },
        { value: 'doc', label: 'Word DOC' },
        { value: 'docx', label: 'Word DOCX' },
        { value: 'xls', label: 'Excel XLS' },
        { value: 'xlsx', label: 'Excel XLSX' },
        { value: 'ppt', label: 'PowerPoint PPT' },
        { value: 'pptx', label: 'PowerPoint PPTX' },
      ],
    },
    {
      label: 'Hình ảnh',
      deep: true,
      extensions: [
        { value: 'png', label: 'PNG' },
        { value: 'jpg', label: 'JPG' },
        { value: 'jpeg', label: 'JPEG' },
        { value: 'tif', label: 'TIF' },
        { value: 'tiff', label: 'TIFF' },
        { value: 'bmp', label: 'BMP' },
        { value: 'gif', label: 'GIF' },
      ],
    },
  ]

  let { ondone } = $props()  
  
  let drives = $state([])  
  let selected = $state([])  
  let selectedExtensions = $state([])
  let scanError = $state('')
  let deepOk = $state(false)  
  let scanning = $state(false)  
  let progress = $state({ total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0, collecting: false })  
  let elapsed = $state(0)  
  let lastDuration = $state(null)  
  let timer = null  
  
  let findings = $state([])  
  let errors = $state([])  
  let filter = $state('')  
  let lastFindingCount = 0  
  let expanded = $state(null)
  
  let collecting = $derived(scanning && (progress.collecting || progress.total === 0))  
  let selectedExtensionCount = $derived(selectedExtensions.length)
  let pct = $derived.by(() => {  
    const deepTotal = progress.deep_total || 0  
    const deepDone = deepTotal - (progress.deep_queue || 0)  
    const total = (progress.total || 0) + deepTotal  
    if (total === 0) return 0  
    return Math.min(100, Math.round(((progress.scanned + deepDone) / total) * 100))  
  })  
  let filtered = $derived(  
    filter ? findings.filter(f => f.path.toLowerCase().includes(filter.toLowerCase())) : findings  
  )  
  let caseCounts = $derived.by(() => {  
    const c = { TUYET_MAT: 0, TOI_MAT: 0, MAT: 0, NGHI_NGO: 0 }  
    for (const f of findings) {  
      if (f.case in c) c[f.case]++  
    }  
    return c  
  })  
  
  onMount(async () => {  
    try {
      drives = (await ListDrives()) || []
    } catch (e) {
      scanError = 'Không tải được danh sách ổ đĩa: ' + e
    }
    try {
      deepOk = await DeepAvailable()
    } catch (e) {
      deepOk = false
    }
    try {
      const cfg = await GetConfig()
      const configuredExtensions = cfg?.Scan?.Extensions || []
      selectedExtensions = deepOk
        ? configuredExtensions
        : configuredExtensions.filter(extension => !['png', 'jpg', 'jpeg', 'tif', 'tiff', 'bmp', 'gif'].includes(extension))
    } catch (e) {
      scanError = 'Không tải được cấu hình loại tệp: ' + e
    }
    await loadResults()  
  
    EventsOn('scan:progress', (p) => {  
      progress = p  
      if (p.findings !== lastFindingCount) {  
        lastFindingCount = p.findings  
        loadResults() // table + stat card cập nhật live  
      }  
    })  
    EventsOn('scan:done', async d => {  
      scanning = false  
      progress = { ...progress, scanned: progress.total, deep_queue: 0, deep_total: progress.deep_total, done: true }  
      lastDuration = d.duration_sec  
      clearInterval(timer)  
      await loadResults()  
    })  
    EventsOn('scan:error', e => { errors = [...errors, { path: String(e), code: 'APP' }] })  
  })  
  
  let loadingResults = false  
  async function loadResults() {  
    if (loadingResults) return  
    loadingResults = true  
    try {  
      const res = await GetResults()  
      findings = (res.findings || []).sort((a, b) => b.score - a.score)  
      errors = res.errors || []  
    } finally {  
      loadingResults = false  
    }  
  }  
  
  function toggle(d) {  
    if (scanning) return  
    selected = selected.includes(d) ? selected.filter(x => x !== d) : [...selected, d]  
  }  

  function toggleExtension(extension, checked) {
    selectedExtensions = checked
      ? [...new Set([...selectedExtensions, extension])]
      : selectedExtensions.filter(value => value !== extension)
    scanError = ''
  }
  
  async function pickDir() {  
    const dir = await PickDirectory()  
    if (dir && !selected.includes(dir)) selected = [...selected, dir]  
  }  
  
  async function start() {
    if (selected.length === 0) {
      scanError = 'Chọn ít nhất một ổ đĩa hoặc thư mục.'
      return
    }
    if (selectedExtensions.length === 0) {
      scanError = 'Chọn ít nhất một loại tệp để quét.'
      return
    }
    scanError = ''
    scanning = true  
    elapsed = 0  
    lastDuration = null  
    findings = []  
    errors = []  
    expanded = null  
    lastFindingCount = 0  
    progress = { total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0, collecting: true }  
    timer = setInterval(() => elapsed++, 1000)  
    try {
      await StartScan(selected, selectedExtensions)
    } catch (e) {
      scanning = false
      progress = { ...progress, collecting: false }
      clearInterval(timer)
      timer = null
      scanError = 'Không thể bắt đầu quét: ' + e
    }
  }  
  
  function stop() { CancelScan() }  
  
  async function exportReport() {  
    try { await ExportReport() } catch (e) { console.error(e) }  
  }  
  
  function toggleExpand(path) {  
    expanded = expanded === path ? null : path  
  }  
  
  function fmtSize(b) {  
    if (!b) return '-'  
    if (b < 1024) return b + ' B'  
    if (b < 1048576) return (b / 1024).toFixed(1) + ' KB'  
    return (b / 1048576).toFixed(1) + ' MB'  
  }  
  function fmtTime(unix) {  
    if (!unix) return '-'  
    return new Date(unix * 1000).toLocaleString('vi-VN')  
  }  
  function fileName(p) { return p.split(/[\\/]/).pop() }  
  function dirName(p) { return p.split(/[\\/]/).slice(0, -1).join('/') }  
  function caseBadge(c) {  
    if (c === 'TUYET_MAT') return 'p'  
    if (c === 'TOI_MAT') return 'r'  
    if (c === 'MAT') return 'y'  
    if (c === 'NGHI_NGO') return 'n'  
    return 'o'  
  }  
  function caseLabel(c) {  
    return { TUYET_MAT: 'TUYỆT MẬT', TOI_MAT: 'TỐI MẬT', MAT: 'MẬT', NGHI_NGO: 'NGHI NGỜ' }[c] || c  
  }  
</script>  
  
<div class="scan-grid">  
  <!-- Cột trái: chọn ổ + tiến trình -->  
  <div class="col-side">  
    <div class="card progress-card">
      <div class="card-head"><h2>Tiến trình</h2><span class="progress-pct">{collecting ? 'Đang chuẩn bị' : pct + '%'}</span></div>
      <div class="bar" class:indet={collecting}><div class="fill" style="width:{collecting ? 30 : pct}%"></div></div>
      <div class="pmeta">
        {#if collecting}
          <span>Đang thu thập file…</span>
        {:else}
          <span>{progress.scanned}/{progress.total} tệp
            {#if progress.deep_total > 0} · OCR {progress.deep_total - progress.deep_queue}/{progress.deep_total}{/if}
          </span>
        {/if}
        <span>{elapsed}s</span>
      </div>
      {#if lastDuration != null}
        <div class="done-note">Hoàn tất trong {lastDuration}s — xem tab Lịch sử để mở report.</div>
      {/if}
    </div>

    <div class="stats">
      <div class="stat"><div class="num">{progress.scanned}</div><div class="lbl">Đã quét</div></div>
      <div class="stat" class:alert={progress.findings > 0}><div class="num">{progress.findings}</div><div class="lbl">Phát hiện</div></div>
      <div class="stat"><div class="num">{errors.length}</div><div class="lbl">Lỗi</div></div>
    </div>

    <div class="card">  
      <div class="card-head">  
        <h2>Nguồn quét</h2>  
        <span class="chip" class:ok={deepOk}>{deepOk ? 'Quét sâu: sẵn sàng' : 'Quét sâu: thiếu công cụ'}</span>  
      </div>  
  
      <div class="drives">  
        {#each drives as d}  
          <button  
            class="drive" class:sel={selected.includes(d.path)}  
            onclick={() => toggle(d.path)} disabled={scanning}  
          >  
            <span class="dpath">{d.path}</span>  
            {#if d.label}<span class="dlabel">{d.label}</span>{/if}  
          </button>  
        {:else}
          <p class="drive-empty">Không tìm thấy ổ đĩa.</p>
        {/each}  
      </div>  
  
      <button class="btn ghost" onclick={pickDir} disabled={scanning}>+ Thêm thư mục…</button>  
  
      {#if selected.length}  
        <div class="sel-list">  
          {#each selected as s}  
            <span class="sel">{s}  
              {#if !scanning}<button class="x" onclick={() => toggle(s)}>×</button>{/if}  
            </span>  
          {/each}  
        </div>  
      {/if}  

      <details class="filetypes">
        <summary>
          <span class="types-summary-copy">
            <strong>Loại tệp cần quét</strong>
            <small title={selectedExtensions.map(value => '.' + value).join(', ')}>
              {selectedExtensions.length ? selectedExtensions.map(value => '.' + value).join(', ') : 'Chưa chọn định dạng'}
            </small>
          </span>
          <span class="type-count">{selectedExtensionCount}</span>
          <span class="type-chevron" aria-hidden="true">⌄</span>
        </summary>
        {#each extensionGroups as group}
          <section class="type-group">
            <div class="type-group-head">
              <h3>{group.label}</h3>
              {#if group.deep && !deepOk}<span class="type-warning">OCR chưa sẵn sàng</span>{/if}
            </div>
            <div class="type-options">
              {#each group.extensions as extension}
                <label
                  class="type-option"
                  class:selected={selectedExtensions.includes(extension.value)}
                  class:unavailable={group.deep && !deepOk}
                >
                  <input
                    type="checkbox"
                    checked={selectedExtensions.includes(extension.value)}
                    disabled={scanning || (group.deep && !deepOk && !selectedExtensions.includes(extension.value))}
                    onchange={(event) => toggleExtension(extension.value, event.currentTarget.checked)}
                  />
                  <span class="type-extension">{extension.value}</span>
                </label>
              {/each}
            </div>
          </section>
        {/each}
        <p class="type-note">
          {#if deepOk}
            Hình ảnh sẽ được kiểm tra bằng OCR.
          {:else}
            Hình ảnh cần công cụ quét sâu/OCR; hiện chưa khả dụng.
          {/if}
        </p>
      </details>
  
      <div class="actions">  
        {#if !scanning}  
          <button class="btn primary" onclick={start} disabled={selected.length === 0 || selectedExtensionCount === 0}>Bắt đầu quét</button>
        {:else}  
          <button class="btn danger" onclick={stop}>Dừng quét</button>  
        {/if}  
      </div>  
      {#if scanError}<p class="scan-error" role="alert">{scanError}</p>{/if}
    </div>
  
  </div>  
  
  <!-- Cột phải: verdict + stat độ mật + kết quả -->  
  <div class="col-main">  
    <div class="case-stats">  
      <div class="cstat tuyetmat">  
        <div class="ctext">  
          <span class="cnum">{caseCounts.TUYET_MAT}</span>  
          <span class="clabel">Tuyệt mật</span>  
        </div>  
      </div>  
      <div class="cstat toimat">  
        <div class="ctext">  
          <span class="cnum">{caseCounts.TOI_MAT}</span>  
          <span class="clabel">Tối mật</span>  
        </div>  
      </div>  
      <div class="cstat mat">  
        <div class="ctext">  
          <span class="cnum">{caseCounts.MAT}</span>  
          <span class="clabel">Mật</span>  
        </div>  
      </div>  
      <div class="cstat nghingo">  
        <div class="ctext">  
          <span class="cnum">{caseCounts.NGHI_NGO}</span>  
          <span class="clabel">Nghi ngờ</span>  
        </div>  
      </div>  
    </div>  
  
    <div class="card">  
      <div class="card-head">  
        <h2>Phát hiện <span class="count">{findings.length}</span></h2>  
        <input class="search" placeholder="Lọc theo tên/đường dẫn…" bind:value={filter} />  
      </div>  
      <div class="tbl-wrap">  
        <table class="tbl">  
          <thead><tr><th>Tệp</th><th>Độ mật</th><th>Điểm</th><th>Quy tắc</th><th>Dung lượng</th><th>Ngày sửa</th></tr></thead>  
          <tbody>  
            {#each filtered as f}  
              <tr class="frow" class:clickable={f.snippets?.length} onclick={() => f.snippets?.length && toggleExpand(f.path)}>  
                <td class="path">  
                  <button class="fname" onclick={(e) => { e.stopPropagation(); OpenPath(f.path) }}>{fileName(f.path)}</button>  
                  <span class="dir">{dirName(f.path)}</span>  
                </td>  
                <td><span class="badge {caseBadge(f.case)}">{caseLabel(f.case)}</span></td>  
                <td><span class="score">{f.score}</span></td>  
                <td class="mono">{f.matched_rules || '-'}</td>  
                <td>{fmtSize(f.size)}</td>  
                <td>{fmtTime(f.mod_time)}</td>  
              </tr>  
              {#if expanded === f.path && f.snippets?.length}  
                <tr class="snippet-row">  
                  <td colspan="6">  
                    {#each f.snippets as snip}  
                      <div class="snippet mono">{snip}</div>  
                    {/each}  
                  </td>  
                </tr>  
              {/if}  
            {:else}  
              <tr><td colspan="6" class="empty muted">Chưa có phát hiện nào</td></tr>  
            {/each}  
          </tbody>  
        </table>  
      </div>  
    </div>  
  
    {#if errors.length}  
      <details class="card err-card">  
        <summary>Lỗi ({errors.length})</summary>  
        <table class="tbl">  
          <tbody>  
            {#each errors as e}  
              <tr><td class="path mono">{e.path}</td><td><span class="badge r">{e.code}</span></td></tr>  
            {/each}  
          </tbody>  
        </table>  
      </details>  
    {/if}  
  </div>  
</div>  
  
<style>  
  .scan-grid {  
    display: grid; grid-template-columns: 300px minmax(0, 1fr); gap: 16px;
    align-items: start;
  }  
  .col-side { display: flex; flex-direction: column; gap: 14px; }
  .col-main { display: flex; flex-direction: column; gap: 16px; min-width: 0; }
  
  .card {  
    background: var(--card); border: 1px solid var(--border);  
    border-radius: 12px; padding: 16px;  
  }  
  .card-head {  
    display: flex; align-items: center; justify-content: space-between;  
    gap: 12px; margin-bottom: 12px;  
  }  
  .card-head h2 { font-size: 14px; font-weight: 700; }  
  .count {  
    display: inline-block; min-width: 22px; text-align: center;  
    background: var(--accent-soft); border-radius: 999px;  
    font-size: 12px; padding: 1px 7px; margin-left: 4px;  
  }  
  
  .chip {  
    font-size: 11px; font-weight: 600; padding: 3px 9px; border-radius: 999px;  
    background: var(--amber-soft); color: var(--amber);  
  }  
  .chip.ok { background: #dcfce7; color: #15803d; }  
  
  .drives {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
    gap: 7px;
    max-height: 150px;
    overflow-y: auto;
  }
  .drive-empty { margin: 0; padding: 14px 8px; border: 1px dashed var(--border); border-radius: 8px; color: var(--muted); font-size: 12px; text-align: center; }
  .drive {  
    display: flex; align-items: center; justify-content: space-between; gap: 8px;  
    padding: 9px 12px; border-radius: 8px; border: 1px solid var(--border);  
    background: var(--bg); font-size: 13px; text-align: left;  
    transition: all 0.12s;  
  }  
  .drive:hover:not(:disabled) { border-color: var(--accent); }  
  .drive.sel { border-color: var(--accent); background: var(--accent-soft); font-weight: 600; }  
  .drive:disabled { opacity: 0.55; }  
  .dpath { font-family: ui-monospace, monospace; }  
  .dlabel { font-size: 11px; color: var(--muted); }  

  .progress-card { position: sticky; top: 0; z-index: 4; box-shadow: 0 3px 12px rgba(15,23,42,.08); }
  .progress-card .card-head { margin-bottom: 10px; }
  .progress-pct { color: var(--accent); font-size: 11px; font-weight: 700; }
  .filetypes { margin-top: 13px; border-top: 1px solid var(--border); }
  .filetypes > summary {
    display: flex; align-items: center; gap: 9px; padding: 11px 1px 2px;
    list-style: none; cursor: pointer;
  }
  .filetypes > summary::-webkit-details-marker { display: none; }
  .types-summary-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; gap: 3px; }
  .types-summary-copy strong { color: var(--text); font-size: 12px; }
  .types-summary-copy small { overflow: hidden; color: var(--muted); font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
  .type-count { display: grid; width: 24px; height: 24px; flex: 0 0 24px; place-items: center; border-radius: 999px; background: var(--accent-soft); color: var(--accent); font-size: 11px; font-weight: 800; }
  .type-chevron { color: var(--muted); font-size: 16px; transition: transform .15s; }
  .filetypes[open] .type-chevron { transform: rotate(180deg); }
  .type-group { margin-top: 12px; }
  .type-group + .type-group { margin-top: 12px; padding-top: 11px; border-top: 1px solid var(--border); }
  .type-group-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 8px; }
  .type-group h3 { margin: 0; color: var(--text); font-size: 11px; font-weight: 700; }
  .type-warning { color: var(--amber); font-size: 9px; font-weight: 700; }
  .type-options { display: flex; flex-wrap: wrap; gap: 6px; }
  .type-option {
    display: flex; min-width: 0; min-height: 32px; align-items: center; justify-content: center; gap: 5px;
    padding: 5px 4px; border: 1px solid var(--border); border-radius: 8px;
    background: #fff; color: var(--muted); cursor: pointer; transition: .15s;
  }
  .type-option:hover:not(.unavailable):not(:has(input:disabled)) { border-color: #94a3b8; }
  .type-option.selected { border-color: #94a3b8; background: #f1f5f9; color: var(--text); }
  .type-option input { width: 13px; height: 13px; margin: 0; accent-color: var(--accent); }
  .type-extension { font-size: 10px; font-weight: 700; }
  .type-option.unavailable { cursor: not-allowed; opacity: .48; }
  .type-note { margin: 10px 0 0; color: var(--muted); font-size: 10px; line-height: 1.4; }
  .scan-error { margin: 10px 0 0; color: var(--red); font-size: 11px; line-height: 1.4; }
  
  .sel-list { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }  
  .sel {  
    display: inline-flex; align-items: center; gap: 6px;  
    background: var(--accent-soft); border-radius: 6px;  
    font-size: 12px; font-family: ui-monospace, monospace; padding: 3px 8px;  
  }  
  .sel .x { background: none; border: none; color: var(--muted); font-size: 14px; padding: 0; cursor: pointer; }  
  .sel .x:hover { color: var(--red); }  
  
  .actions { margin-top: 14px; }  
  .btn { width: 100%; padding: 10px; border-radius: 8px; font-size: 14px; font-weight: 600; }  
  .btn.primary { background: var(--accent); color: #fafafa; }  
  .btn.primary:hover:not(:disabled) { background: var(--accent-hover); }  
  .btn.primary:disabled { opacity: 0.4; }  
  .btn.danger { background: var(--red); color: #fff; }  
  .btn.ghost {  
    width: 100%; margin-top: 10px; padding: 8px;  
    background: none; border: 1px dashed var(--border); border-radius: 8px;  
    color: var(--muted); font-size: 13px;  
  }  
  .btn.ghost:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }  
  
  .bar { height: 8px; background: var(--accent-soft); border-radius: 999px; overflow: hidden; }  
  .fill { height: 100%; background: var(--accent); border-radius: 999px; transition: width 0.3s; }  
  .bar.indet .fill { animation: indet 1.2s ease-in-out infinite; }  
  @keyframes indet { 0% { margin-left: -30%; } 100% { margin-left: 100%; } }  
  .pmeta { display: flex; justify-content: space-between; font-size: 12px; color: var(--muted); margin-top: 8px; }  
  .done-note { margin-top: 10px; font-size: 12px; color: #15803d; }  
  
  .stats { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }  
  .stat {  
    background: var(--card); border: 1px solid var(--border);  
    border-radius: 10px; padding: 12px; text-align: center;  
  }  
  .stat.alert { border-color: var(--red); }  
  .stat.alert .num { color: var(--red); }  
  .num { font-size: 22px; font-weight: 800; }  
  .lbl { font-size: 11px; color: var(--muted); margin-top: 2px; }  
  
  /* Stat card độ mật — tinted card */  
  .case-stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; }  
  .cstat {  
    display: flex; align-items: center; justify-content: center;  
    border-radius: 12px; padding: 14px 16px;  
    border: 1px solid transparent;  
    transition: transform 0.15s, box-shadow 0.15s;  
  }  
  .cstat:hover { transform: translateY(-1px); box-shadow: 0 4px 12px rgba(0,0,0,0.08); }  
  .ctext { display: flex; flex-direction: column; gap: 2px; text-align: center; }  
  .cnum { font-size: 26px; font-weight: 800; line-height: 1; }  
  .clabel { font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px; opacity: 0.75; }  
  
  .cstat.tuyetmat { background: #f4f4f5; border-color: #d4d4d8; color: #18181b; }  
  .cstat.toimat   { background: #fef2f2; border-color: #fecaca; color: #b91c1c; }  
  .cstat.mat      { background: #fffbeb; border-color: #fde68a; color: #b45309; }  
  .cstat.nghingo  { background: #fff7ed; border-color: #fed7aa; color: #c2410c; }  
  
  .search {  
    padding: 7px 12px; border: 1px solid var(--border); border-radius: 8px;  
    font-size: 13px; width: 220px; background: var(--bg);  
  }  
  .search:focus { outline: none; border-color: var(--accent); }  
  
  .tbl-wrap { max-height: 60vh; overflow-y: auto; }  
  .tbl { width: 100%; border-collapse: collapse; font-size: 13px; }  
  .tbl th {  
    text-align: left; font-size: 11px; text-transform: uppercase; letter-spacing: 0.5px;  
    color: var(--muted); padding: 8px 10px; border-bottom: 1px solid var(--border);  
    position: sticky; top: 0; background: var(--card);  
  }  
  .tbl td { padding: 9px 10px; border-bottom: 1px solid #f4f4f5; vertical-align: top; }  
  .tbl tbody tr:hover { background: #fafafa; }  
  .frow.clickable { cursor: pointer; }  
  .path .fname { background: none; border: none; padding: 0; font-size: 13px; font-weight: 600; color: var(--text); cursor: pointer; text-align: left; }  
  .path .fname:hover { text-decoration: underline; }  
  .path .dir { display: block; font-size: 11px; color: var(--muted); font-family: ui-monospace, monospace; word-break: break-all; }  
  .mono { font-family: ui-monospace, monospace; font-size: 12px; }  
  .score {  
    display: inline-block; min-width: 28px; text-align: center;  
    background: var(--accent-soft); border-radius: 6px; font-weight: 700; padding: 2px 6px;  
  }  
  .snippet-row td { background: #fafafa; padding: 8px 14px; }  
  .snippet {  
    font-size: 12px; color: var(--muted);  
    border-left: 3px solid var(--accent-soft); padding: 6px 10px; margin: 4px 0;  
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;  
  }  
  .badge { display: inline-block; padding: 3px 10px; border-radius: 999px; font-size: 11px; font-weight: 700; white-space: nowrap; }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.n { background: #fff7ed; color: #c2410c; }  
  .badge.p { background: var(--accent); color: #fafafa; }  
  .badge.o { background: var(--accent-soft); color: var(--muted); }  
  .empty { padding: 28px 0; text-align: center; }  
  .muted { color: var(--muted); }  
  .err-card summary { font-size: 14px; font-weight: 700; cursor: pointer; }  
  .err-card .tbl { margin-top: 10px; }  

  @media (max-width: 900px) {
    .scan-grid { grid-template-columns: 1fr; }
    .col-side { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; }
    .stats { grid-column: 1 / -1; }
    .drives { grid-template-columns: repeat(auto-fill, minmax(160px, 1fr)); }
  }
  @media (max-width: 560px) {
    .col-side { display: flex; }
    .case-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .stats { gap: 7px; }
    .stat { padding: 9px 5px; }
    .num { font-size: 19px; }
  }
</style>  