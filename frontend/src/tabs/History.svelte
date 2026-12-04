<script>  
  import { onMount } from 'svelte'  
  import { ListReports, OpenPath } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let reports = $state([])  
  
  async function load() {  
    reports = (await ListReports()) || []  
  }  
  
  function name(p) { return p.split(/[\\/]/).pop() }  
  function dir(p)  { return p.split(/[\\/]/).slice(0, -1).join('/') }  
  
  function fmtName(n) {  
    // scan_report_2026-12-03_14-01.xlsx -> 03/12/2026 14:01  
    const m = n.match(/(\d{4})-(\d{2})-(\d{2})[_-](\d{2})-(\d{2})/)  
    return m ? `${m[3]}/${m[2]}/${m[1]} ${m[4]}:${m[5]}` : n  
  }  
  
  onMount(() => {  
    load()  
    const off = EventsOn('scan:done', load) // refresh khi quét xong  
    return off  
  })  
</script>  
  
<div class="card">  
  <div class="card-head">  
    <h3>Lịch sử quét</h3>  
    <button class="btn ghost" onclick={load}>↻ Tải lại</button>  
  </div>  
  
  {#if reports.length === 0}  
    <p class="empty muted">Chưa có report nào. Report được tạo sau mỗi lần quét.</p>  
  {:else}  
    <table>  
      <thead>  
        <tr><th>Report</th><th>Thời gian</th><th></th></tr>  
      </thead>  
      <tbody>  
        {#each reports as r}  
          <tr>  
            <td class="mono">{name(r)}</td>  
            <td class="muted">{fmtName(name(r))}</td>  
            <td class="act">  
              <button class="btn ghost" onclick={() => OpenPath(r)}>Mở</button>  
              <button class="btn ghost" onclick={() => OpenPath(dir(r))}>Thư mục</button>  
            </td>  
          </tr>  
        {/each}  
      </tbody>  
    </table>  
  {/if}  
</div>  
  
<style>  
  .card {  
    background: var(--card); border: 1px solid var(--card-border);  
    border-radius: 14px; padding: 18px 20px; box-shadow: var(--shadow);  
  }  
  .card-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; }  
  .card-head h3 { font-size: 15px; font-weight: 700; }  
  .btn {  
    padding: 7px 14px; border-radius: 8px; font-size: 13px; font-weight: 600;  
    border: 1px solid var(--card-border); background: var(--card); cursor: pointer;  
  }  
  .btn.ghost:hover { background: var(--accent-soft); color: var(--accent); border-color: var(--accent); }  
  table { width: 100%; border-collapse: collapse; }  
  th {  
    text-align: left; font-size: 11px; font-weight: 700; text-transform: uppercase;  
    letter-spacing: 0.4px; color: var(--muted); padding: 8px 10px;  
    border-bottom: 1px solid var(--card-border);  
  }  
  td { padding: 10px; font-size: 13px; border-bottom: 1px solid #f1f4f9; }  
  tr:hover td { background: #fafbfd; }  
  .mono { font-family: ui-monospace, monospace; font-size: 12px; }  
  .muted { color: var(--muted); }  
  .act { text-align: right; white-space: nowrap; }  
  .act .btn { margin-left: 6px; padding: 5px 12px; font-size: 12px; }  
  .empty { padding: 24px 0; text-align: center; font-size: 13px; }  
</style>  