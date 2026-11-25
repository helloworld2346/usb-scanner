<script>  
  import { onMount } from 'svelte'  
  import { GetResults, OpenPath } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let data = $state({ findings: [], errors: [], verdict: '' })  
  
  async function reload() { data = await GetResults() }  
  onMount(() => {  
    reload()  
    EventsOn('scan:done', reload)  
  })  
  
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
  function openFile(path) { OpenPath(path) }  
</script>  
  
<div
  class="verdict"
  class:VI_PHAM={data.verdict === 'VI_PHAM'}
  class:NGHI_NGO={data.verdict === 'NGHI_NGO'}
  class:SACH={data.verdict === 'SACH'}
>
  &gt;&gt; KET LUAN: {data.verdict || '...'} &lt;&lt;  
</div>  
<button class="btn" onclick={reload}>[~] TAI LAI</button>  
  
<div class="card">  
  <table>  
    <thead>  
      <tr><th>PATH</th><th>CASE</th><th>TYPE</th><th>SCORE</th><th>RULES</th><th>SIZE</th><th>MODIFIED</th><th>SHA256</th></tr>  
    </thead>  
    <tbody>  
      {#each data.findings as f}  
        <tr>  
          <td class="path" title="Click de mo file" onclick={() => openFile(f.path)}>{f.path}</td>  
          <td><span class="badge" class:r={f.case === 'TUYET_MAT'} class:y={f.case === 'TOI_MAT' || f.case === 'MAT'}>{f.case}</span></td>  
          <td>{f.marker_type}</td>  
          <td class="num">{f.score}</td>  
          <td class="dim">{f.matched_rules}</td>  
          <td class="num dim">{fmtSize(f.size)}</td>  
          <td class="dim">{fmtTime(f.mod_time)}</td>  
          <td class="dim sha">{(f.sha256 || '').slice(0, 10)}…</td>  
        </tr>  
      {/each}  
      {#if !data.findings?.length}  
        <tr><td colspan="8" class="empty">-- KHONG CO FINDING --</td></tr>  
      {/if}  
    </tbody>  
  </table>  
</div>  
  
{#if data.errors?.length}  
  <div class="sec">&gt; LOI ({data.errors.length})</div>  
  <div class="card">  
    <table>  
      <thead><tr><th>PATH</th><th>CODE</th></tr></thead>  
      <tbody>  
        {#each data.errors as e}  
          <tr>  
            <td class="path" onclick={() => openFile(e.path)}>{e.path}</td>  
            <td class="err">{e.code}</td>  
          </tr>  
        {/each}  
      </tbody>  
    </table>  
  </div>  
{/if}  
  
<style>  
  .verdict {  
    padding: 14px; text-align: center; font-size: 22px; font-weight: 900;
    letter-spacing: 4px; border: 3px solid; margin-bottom: 14px;
  }  
  .verdict.VI_PHAM { color: var(--red); border-color: var(--red); background: rgba(214, 69, 51, 0.12); }
  .verdict.NGHI_NGO { color: var(--khaki); border-color: var(--khaki); background: rgba(201, 180, 88, 0.1); }
  .verdict.SACH { color: var(--green); border-color: var(--green); background: rgba(143, 181, 115, 0.1); }
  .btn { background: transparent; border: 1px solid var(--card-border); color: var(--khaki); padding: 6px 14px; margin-bottom: 12px; }
  .sec { color: var(--khaki); font-weight: 700; margin: 16px 0 8px; }
  table { width: 100%; border-collapse: collapse; font-size: 12px; }  
  th {  
    text-align: left; padding: 8px; color: var(--khaki);
    border-bottom: 2px solid var(--khaki); letter-spacing: 1px; font-size: 11px;
  }  
  td { padding: 7px 8px; border-bottom: 1px solid var(--card-border); vertical-align: top; }
  tr:hover td { background: rgba(201, 180, 88, 0.06); }
  .path { color: var(--ink); word-break: break-all; cursor: pointer; }  
  .path:hover { color: var(--khaki); text-decoration: underline; }
  .num { text-align: right; }  
  .dim { color: var(--muted); }  
  .sha { font-size: 11px; }  
  .err { color: var(--red); }  
  .empty { text-align: center; color: var(--muted); padding: 20px; }  
  .badge { border: 1px solid; padding: 1px 6px; font-size: 10px; letter-spacing: 1px; color: var(--muted); }
  .badge.r { border-color: var(--red); color: var(--red); font-weight: 700; }  
  .badge.y { border-color: var(--khaki); color: var(--khaki); }
</style>  