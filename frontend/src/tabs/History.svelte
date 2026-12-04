<script>  
  import { onMount } from 'svelte'  
  import { ListReports, OpenPath } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let reports = $state([])  
  let loading = $state(true)  
  
  async function load() {  
    loading = true  
    try {  
      reports = ((await ListReports()) || []).sort().reverse()  
    } catch {  
      reports = []  
    } finally {  
      loading = false  
    }  
  }  
  
  onMount(() => {  
    load()  
    return EventsOn('scan:done', load)  
  })  
  
  function fileName(p) {  
    const parts = p.split(/[\\/]/)  
    return parts[parts.length - 1]  
  }  
  
  function dirName(p) {  
    const parts = p.split(/[\\/]/)  
    parts.pop()  
    return parts.join('/') || p  
  }  
  
  // scan_report_20261204_153045.xlsx -> "15:30:45 04/12/2026"  
  function parseTime(p) {  
    const m = fileName(p).match(/(\d{8})[_-]?(\d{6})/)  
    if (!m) return ''  
    const d = m[1], t = m[2]  
    return `${t.slice(0,2)}:${t.slice(2,4)}:${t.slice(4,6)} · ${d.slice(6,8)}/${d.slice(4,6)}/${d.slice(0,4)}`  
  }  
  
  function openFile(p) { OpenPath(p) }  
  function openDir(p) { OpenPath(dirName(p)) }  
</script>  
  
<div class="page">  
  <div class="page-head">  
    <div>  
      <h2>Lịch sử quét</h2>  
      <p class="sub">{reports.length} báo cáo đã lưu</p>  
    </div>  
    <button class="btn ghost" onclick={load} disabled={loading}>  
      {loading ? 'Đang tải…' : '↻ Tải lại'}  
    </button>  
  </div>  
  
  {#if loading}  
    <div class="card empty muted">Đang tải…</div>  
  {:else if reports.length === 0}  
    <div class="card empty">  
      <svg class="empty-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">  
        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>  
        <path d="M14 2v6h6"/>  
      </svg>  
      <p class="empty-title">Chưa có báo cáo nào</p>  
      <p class="muted">Báo cáo sẽ xuất hiện ở đây sau mỗi lần quét xong</p>  
    </div>  
  {:else}  
    <div class="report-list">  
      {#each reports as r}  
        <div class="report-card">  
          <div class="ricon">  
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">  
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>  
              <path d="M14 2v6h6"/>  
              <path d="M9 13h6M9 17h6"/>  
            </svg>  
          </div>  
          <div class="rinfo">  
            <span class="rname" title={r}>{fileName(r)}</span>  
            <span class="rmeta">  
              {#if parseTime(r)}<span class="rtime">{parseTime(r)}</span>{/if}  
              <span class="rdir" title={r}>{dirName(r)}</span>  
            </span>  
          </div>  
          <div class="ractions">  
            <button class="btn sm" onclick={() => openFile(r)}>Mở</button>  
            <button class="btn sm ghost" onclick={() => openDir(r)}>Thư mục</button>  
          </div>  
        </div>  
      {/each}  
    </div>  
  {/if}  
</div>  
  
<style>  
  .page { display: flex; flex-direction: column; gap: 16px; }  
  
  .page-head { display: flex; align-items: center; justify-content: space-between; }  
  .page-head h2 { font-size: 18px; font-weight: 700; }  
  .sub { font-size: 12px; color: var(--muted); margin-top: 2px; }  
  
  .card {  
    background: #fff; border: 1px solid var(--border);  
    border-radius: 12px; padding: 16px;  
  }  
  
  .empty {  
    display: flex; flex-direction: column; align-items: center;  
    gap: 6px; padding: 48px 20px; text-align: center;  
  }  
  .empty-icon { width: 40px; height: 40px; color: var(--muted); opacity: 0.5; margin-bottom: 4px; }  
  .empty-title { font-size: 14px; font-weight: 600; }  
  .muted { color: var(--muted); font-size: 13px; }  
  
  .report-list { display: flex; flex-direction: column; gap: 8px; }  
  
  .report-card {  
    display: flex; align-items: center; gap: 14px;  
    background: #fff; border: 1px solid var(--border);  
    border-radius: 12px; padding: 12px 16px;  
    transition: border-color 0.15s, box-shadow 0.15s;  
  }  
  .report-card:hover {  
    border-color: var(--accent);  
    box-shadow: 0 2px 8px rgba(24, 24, 27, 0.06);  
  }  
  
  .ricon {  
    width: 40px; height: 40px; border-radius: 10px; flex-shrink: 0;  
    background: var(--accent-soft); color: var(--accent);  
    display: flex; align-items: center; justify-content: center;  
  }  
  .ricon svg { width: 20px; height: 20px; }  
  
  .rinfo { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }  
  .rname {  
    font-size: 13.5px; font-weight: 600;  
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;  
  }  
  .rmeta { display: flex; align-items: center; gap: 10px; min-width: 0; }  
  .rtime {  
    font-size: 12px; font-weight: 600; color: var(--accent);  
    background: var(--accent-soft); padding: 1px 8px; border-radius: 999px;  
    white-space: nowrap;  
  }  
  .rdir {  
    font-size: 11.5px; color: var(--muted); font-family: monospace;  
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;  
  }  
  
  .ractions { display: flex; gap: 6px; flex-shrink: 0; }  
  
  .btn {  
    padding: 8px 16px; border-radius: 8px; font-size: 13px; font-weight: 600;  
    background: var(--accent); color: #fafafa; border: none; cursor: pointer;  
    transition: opacity 0.15s;  
  }  
  .btn:hover { opacity: 0.85; }  
  .btn:disabled { opacity: 0.5; cursor: default; }  
  .btn.sm { padding: 6px 12px; font-size: 12px; }  
  .btn.ghost {  
    background: transparent; color: var(--text);  
    border: 1px solid var(--border);  
  }  
  .btn.ghost:hover { border-color: var(--accent); color: var(--accent); opacity: 1; }  
</style>  