<script>  
  import { onMount } from 'svelte'  
  import { GetResults } from '../../wailsjs/go/main/App'  
  
  let findings = []  
  let errors = []  
  let verdict = ''  
  let filterCase = ''  
  let filterType = ''  
  let selectedRow = null  
  
  onMount(load)  
  
  async function load() {  
    const r = await GetResults()  
    findings = r.findings || []  
    errors = r.errors || []  
    verdict = r.verdict || ''  
  }  
  
  $: filtered = findings.filter(f =>  
    (!filterCase || f.case === filterCase) && (!filterType || f.marker_type === filterType)  
  )  
  
  const verdictColor = { VI_PHAM: '#b00', NGHI_NGO: '#c80', SACH: '#2a7' }  
</script>  
  
<h2>Kết quả</h2>  
  
{#if verdict}  
  <div class="banner" style="background: {verdictColor[verdict] || '#888'}">{verdict}</div>  
{/if}  
  
<div class="filters">  
  <select bind:value={filterCase}>  
    <option value="">Tất cả case</option>  
    <option>TUYET_MAT</option><option>TOI_MAT</option><option>MAT</option><option>NGHI_NGO</option>  
  </select>  
  <select bind:value={filterType}>  
    <option value="">Tất cả type</option>  
    <option>text</option><option>stamp</option>  
  </select>  
  <button on:click={load}>Tải lại</button>  
</div>  
  
<table>  
  <thead><tr><th>Path</th><th>Case</th><th>Type</th><th>Score</th><th>Rules</th><th>SHA256</th></tr></thead>  
  <tbody>  
    {#each filtered as f}  
      <tr on:click={() => (selectedRow = f)} class:sel={selectedRow === f}>  
        <td>{f.path}</td><td>{f.case}</td><td>{f.marker_type}</td>  
        <td>{f.score}</td><td>{f.matched_rules}</td>  
        <td class="hash">{f.sha256?.slice(0, 12)}…</td>  
      </tr>  
    {/each}  
  </tbody>  
</table>  
  
{#if errors.length}  
  <h3>Lỗi ({errors.length})</h3>  
  <table>  
    <thead><tr><th>Path</th><th>Code</th></tr></thead>  
    <tbody>{#each errors as e}<tr><td>{e.path}</td><td>{e.code}</td></tr>{/each}</tbody>  
  </table>  
{/if}  
  
<style>  
  .banner { color: #fff; font-size: 20px; font-weight: bold; padding: 12px; margin-bottom: 12px; }  
  table { border-collapse: collapse; width: 100%; margin-top: 8px; }  
  td, th { border: 1px solid #ccc; padding: 4px 8px; font-size: 13px; text-align: left; }  
  tr.sel { background: #def; }  
  .hash { font-family: monospace; }  
  .filters { display: flex; gap: 8px; }  
</style>  