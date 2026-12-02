<script>  
  import { onMount } from 'svelte'  
  import { GetResults, OpenPath } from '../../wailsjs/go/main/App'  
  
  let findings = $state([])  
  let errors = $state([])  
  let filter = $state('')  
  let selectedFinding = $state(null)
  
  onMount(load)  
  
  async function load() {  
    const r = await GetResults()  
    findings = r.findings || []  
    errors = r.errors || []  
  }  
  
  let filtered = $derived(  
    filter  
      ? findings.filter(f => f.path.toLowerCase().includes(filter.toLowerCase()))  
      : findings  
  )  
  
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

  function riskOf(f) {
    if (f.case === 'TUYET_MAT' || f.case === 'TOI_MAT' || f.score >= 100)
      return { label: 'Nguy cơ cao', cls: 'risk-high' }
    if (f.score >= 50) return { label: 'Nghi vấn', cls: 'risk-mid' }
    return { label: 'Thấp', cls: 'risk-low' }
  }

  function ruleIds(f) {
    return (f.matched_rules || '').split(',').filter(Boolean)
  }
</script>  
  
<div class="stats">  
  <div class="stat red"><div class="ic">!</div><div><div class="num">{findings.length}</div><div class="lbl">Phát hiện</div></div></div>  
  <div class="stat amber"><div class="ic">×</div><div><div class="num">{errors.length}</div><div class="lbl">Lỗi</div></div></div>  
  <div class="stat blue"><div class="ic">◈</div><div><div class="num">{new Set(findings.map(f => f.case)).size}</div><div class="lbl">Loại độ mật</div></div></div>  
  <div class="stat green"><div class="ic">▣</div><div><div class="num">{new Set(findings.map(f => f.path.split('/').slice(0, -1).join('/'))).size}</div><div class="lbl">Thư mục</div></div></div>  
</div>  
  
<div class="card">  
  <div class="card-head">  
    <h3>Phát hiện</h3>  
    <div class="actions">  
      <input class="search" placeholder="Lọc theo đường dẫn..." bind:value={filter} />  
      <button class="btn ghost" onclick={load}>Tải lại</button>  
    </div>  
  </div>  
  {#if filtered.length === 0}  
    <p class="empty">Không có phát hiện nào.</p>  
  {:else}  
    <div class="tbl">  
      <table>  
        <thead>  
          <tr><th>Đường dẫn</th><th>Độ mật</th><th>Đánh giá</th><th>Loại</th><th>Điểm</th><th>Quy tắc</th><th>Dung lượng</th><th>Ngày sửa</th><th>SHA256</th></tr>
        </thead>  
        <tbody>  
          {#each filtered as f}  
            {@const risk = riskOf(f)}
            <tr class="frow" class:selected={selectedFinding === f} onclick={() => (selectedFinding = f)}>
              <td class="path"><a href={"#"} title="Mở file" onclick={(e) => { e.preventDefault(); OpenPath(f.path) }}>{f.path}</a></td>  
              <td><span class="badge {f.case === 'TUYET_MAT' ? 'r' : f.case === 'NGHI_NGO' ? 'n' : 'y'}">{caseLabel(f.case)}</span></td>  
              <td class={risk.cls}>{risk.label}</td>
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
  {#if selectedFinding}
    {@const risk = riskOf(selectedFinding)}
    <section class="detail-panel">
      <div class="detail-head">
        <strong>{selectedFinding.path}</strong>
        <button class="close-x" aria-label="Đóng chi tiết" onclick={() => (selectedFinding = null)}>✕</button>
      </div>
      <div class="detail-meta">
        <span class={risk.cls}>{risk.label}</span> · {caseLabel(selectedFinding.case)} · điểm {selectedFinding.score} ·
        {fmtSize(selectedFinding.size)} · {fmtTime(selectedFinding.mod_time)}
      </div>
      <div class="detail-sec">Quy tắc khớp</div>
      <div class="detail-tags">
        {#if ruleIds(selectedFinding).length}
          {#each ruleIds(selectedFinding) as id, i}
            <span title={selectedFinding.matched_patterns?.[i] || ''}>{id}</span>
          {/each}
        {:else}
          <span>—</span>
        {/if}
      </div>
      <div class="detail-sec">Đoạn văn bản khớp</div>
      <div class="detail-snippets">
        {#if selectedFinding.snippets?.length}
          {#each selectedFinding.snippets as snippet}
            <div>{snippet}</div>
          {/each}
        {:else}
          <div class="empty">Không có snippet</div>
        {/if}
      </div>
    </section>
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
  .stat .lbl { font-size: 11px; color: var(--muted); margin-top: 2px; }  
  .stat.red .ic { background: var(--red-soft); color: var(--red); }  
  .stat.amber .ic { background: var(--amber-soft); color: var(--amber); }  
  .stat.blue .ic { background: var(--accent-soft); color: var(--accent); }  
  .stat.green .ic { background: var(--green-soft); color: var(--green); }  
  
  .card { margin-bottom: 16px; }  
  .card-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; gap: 12px; flex-wrap: wrap; }  
  .card-head h3 { margin: 0; font-size: 15px; font-weight: 700; }  
  .actions { display: flex; gap: 8px; align-items: center; }  
  .search { width: 240px; }  
  .btn.ghost {  
    background: #f1f4f9; color: var(--ink); font-size: 12px;  
    font-weight: 600; padding: 9px 14px; border: 1px solid var(--card-border);  
  }  
  .btn.ghost:hover { background: #e8ecf3; }  
  
  table { width: 100%; border-collapse: collapse; font-size: 13px; }  
  th {  
    text-align: left; padding: 10px 12px; color: var(--muted);  
    font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.5px;  
    border-bottom: 1px solid var(--card-border); background: #f8fafc;  
  }  
  th:first-child { border-radius: 10px 0 0 0; }  
  th:last-child { border-radius: 0 10px 0 0; }  
  td { padding: 10px 12px; border-bottom: 1px solid #f1f4f9; }  
  tr:last-child td { border-bottom: 0; }  
  tr:hover td { background: #f8fafc; }  
  .path { font-family: ui-monospace, monospace; font-size: 12px; color: var(--accent); cursor: pointer; word-break: break-all; }  
  .path:hover { text-decoration: underline; }  
  .num { font-variant-numeric: tabular-nums; }  
  .muted { color: var(--muted); font-size: 12px; }  
  
  .badge { display: inline-block; padding: 3px 10px; border-radius: 999px; font-size: 11px; font-weight: 700; }  
  .badge.r { background: var(--red-soft); color: var(--red); }  
  .badge.y { background: var(--amber-soft); color: var(--amber); }  
  .badge.n { background: #f1f4f9; color: var(--muted); }  
  .badge.b { background: var(--accent-soft); color: var(--accent); }  
  .badge.p { background: var(--violet-soft); color: var(--violet); }  
  .badge.o { background: var(--amber-soft); color: var(--amber); }  
  tr.frow { cursor: pointer; }
  tr.frow:hover td, tr.frow.selected td { background: var(--accent-soft); }
  .risk-high { color: var(--red); font-weight: 600; }
  .risk-mid { color: var(--amber); font-weight: 600; }
  .risk-low { color: var(--muted); }
  .detail-panel {
    margin-top: 12px; border: 1px solid var(--card-border);
    border-radius: 10px; background: var(--bg); padding: 14px 16px;
  }
  .detail-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .detail-head strong { font-size: 13px; word-break: break-all; }
  .detail-meta { font-size: 12px; color: var(--muted); margin: 6px 0 10px; }
  .detail-sec {
    font-size: 11px; font-weight: 600; text-transform: uppercase;
    letter-spacing: 0.4px; color: var(--muted); margin: 10px 0 6px;
  }
  .detail-tags { display: flex; flex-wrap: wrap; gap: 6px; }
  .detail-tags span {
    font-size: 11.5px; background: var(--accent-soft); color: var(--accent);
    border-radius: 6px; padding: 3px 8px; font-family: Consolas, monospace;
  }
  .detail-snippets div {
    font-family: Consolas, monospace; font-size: 12px; background: var(--card);
    border: 1px solid var(--card-border); border-radius: 6px; padding: 8px 10px;
    margin-bottom: 6px; white-space: pre-wrap; word-break: break-word;
  }
  .close-x { background: transparent; color: var(--muted); font-size: 16px; }
</style>  