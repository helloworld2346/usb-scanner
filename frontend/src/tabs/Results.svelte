<script>  
  import { onMount } from 'svelte'  
  import { GetResults } from '../../wailsjs/go/main/App'  
  
  let findings = $state([])  
  let errors = $state([])  
  let verdict = $state('')  
  let filter = $state('')  
  let sortKey = $state('score')  
  let sortDesc = $state(true)  
  
  async function load() {  
    const r = await GetResults()  
    findings = r.findings || []  
    errors = r.errors || []  
    verdict = r.verdict || ''  
  }  
  onMount(load)  
  
  function toggleSort(k) {  
    if (sortKey === k) sortDesc = !sortDesc  
    else { sortKey = k; sortDesc = true }  
  }  
  
  let filtered = $derived(  
    findings  
      .filter(f => !filter || f.path.toLowerCase().includes(filter.toLowerCase()) || f.case.includes(filter.toUpperCase()))  
      .toSorted((a, b) => {  
        const va = a[sortKey] ?? '', vb = b[sortKey] ?? ''  
        const c = typeof va === 'number' ? va - vb : String(va).localeCompare(String(vb))  
        return sortDesc ? -c : c  
      })  
  )  
  
  const caseColor = { TUYET_MAT: '#c0392b', TOI_MAT: '#e67e22', MAT: '#b7950b', NGHI_NGO: '#7f8c8d' }  
  const caseLabel = { TUYET_MAT: 'TUYỆT MẬT', TOI_MAT: 'TỐI MẬT', MAT: 'MẬT', NGHI_NGO: 'NGHI NGỜ' }  
  const verdictLabel = { VI_PHAM: 'VI PHẠM', NGHI_NGO: 'NGHI NGỜ', SACH: 'SẠCH' }  
</script>  
  
<div class="head">  
  <h2>Kết quả quét</h2>  
  {#if verdict}  
    <span class="verdict" style="background:{verdict === 'VI_PHAM' ? '#c0392b' : verdict === 'NGHI_NGO' ? '#e67e22' : '#27ae60'}">  
      {verdictLabel[verdict] || verdict}  
    </span>  
  {/if}  
  <span class="spacer"></span>  
  <input placeholder="Lọc theo path / case..." bind:value={filter} />  
  <button onclick={load}>Tải lại</button>  
</div>  
  
<div class="card">  
  <table>  
    <thead>  
      <tr>  
        <th onclick={() => toggleSort('path')}>Path {sortKey === 'path' ? (sortDesc ? '↓' : '↑') : ''}</th>  
        <th onclick={() => toggleSort('case')}>Độ mật {sortKey === 'case' ? (sortDesc ? '↓' : '↑') : ''}</th>  
        <th onclick={() => toggleSort('marker_type')}>Loại {sortKey === 'marker_type' ? (sortDesc ? '↓' : '↑') : ''}</th>  
        <th onclick={() => toggleSort('score')}>Score {sortKey === 'score' ? (sortDesc ? '↓' : '↑') : ''}</th>  
        <th>Rules</th>  
        <th>SHA-256</th>  
      </tr>  
    </thead>  
    <tbody>  
      {#each filtered as f}  
        <tr>  
          <td class="path" title={f.path}>{f.path}</td>  
          <td><span class="badge" style="background:{caseColor[f.case] || '#7f8c8d'}">{caseLabel[f.case] || f.case}</span></td>  
          <td>{f.marker_type}</td>  
          <td class="num">{f.score}</td>  
          <td class="mono">{f.matched_rules}</td>  
          <td class="mono hash" title={f.sha256}>{(f.sha256 || '').slice(0, 12)}…</td>  
        </tr>  
      {:else}  
        <tr><td colspan="6" class="empty">Chưa có finding nào</td></tr>  
      {/each}  
    </tbody>  
  </table>  
</div>  
  
{#if errors.length}  
  <h3>Lỗi ({errors.length})</h3>  
  <div class="card">  
    <table>  
      <thead><tr><th>Path</th><th>Code</th></tr></thead>  
      <tbody>  
        {#each errors as e}  
          <tr><td class="path" title={e.path}>{e.path}</td><td><span class="err">{e.code}</span></td></tr>  
        {/each}  
      </tbody>  
    </table>  
  </div>  
{/if}  
  
<style>  
  .head { display: flex; align-items: center; gap: 12px; margin-bottom: 14px; }  
  h2 { margin: 0; font-size: 18px; }  
  h3 { font-size: 15px; margin: 20px 0 10px; }  
  .spacer { flex: 1; }  
  .verdict { color: #fff; font-weight: 700; padding: 4px 14px; border-radius: 6px; font-size: 14px; }  
  input { padding: 7px 10px; border: 1px solid #d0d5dd; border-radius: 6px; width: 260px; }  
  button { padding: 7px 14px; border: 1px solid #d0d5dd; border-radius: 6px; background: #fff; cursor: pointer; }  
  .card { background: #fff; border: 1px solid #e4e7ec; border-radius: 10px; overflow: hidden; }  
  table { width: 100%; border-collapse: collapse; font-size: 13px; }  
  th { text-align: left; padding: 10px 12px; background: #f9fafb; border-bottom: 1px solid #e4e7ec; cursor: pointer; user-select: none; white-space: nowrap; }  
  td { padding: 9px 12px; border-bottom: 1px solid #f0f2f5; vertical-align: top; }  
  tr:hover td { background: #f8faff; }  
  .path { max-width: 420px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-family: monospace; font-size: 12px; }  
  .badge { color: #fff; padding: 2px 10px; border-radius: 10px; font-size: 11px; font-weight: 600; white-space: nowrap; }  
  .num { text-align: right; font-weight: 600; }  
  .mono { font-family: monospace; font-size: 12px; }  
  .hash { color: #667; }  
  .err { color: #c0392b; font-family: monospace; font-size: 12px; }  
  .empty { text-align: center; color: #98a2b3; padding: 30px; }  
</style>  