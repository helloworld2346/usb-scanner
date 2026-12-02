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