<script>  
  import { onMount } from 'svelte'  
  import { ListRules } from '../../wailsjs/go/main/App'  
  
  let rules = $state([])  
  let testText = $state('')  
  
  onMount(async () => {  
    try {  
      rules = (await ListRules()) || []  
    } catch { rules = [] }  
  })  
  
  function testRule(r) {  
    if (!testText) return false  
    try {  
      if (r.is_regex) {  
        const re = new RegExp(r.pattern, r.case_sensitive ? '' : 'i')  
        return re.test(testText)  
      }  
      const hay = r.case_sensitive ? testText : testText.toLowerCase()  
      const needle = r.case_sensitive ? r.pattern : r.pattern.toLowerCase()  
      return hay.includes(needle)  
    } catch { return false }  
  }  
  
  let testResults = $derived(testText ? rules.filter(testRule).map(r => r.id) : [])  
</script>  
  
<h2>Rules</h2>  
  
<h3>Test pattern</h3>  
<textarea bind:value={testText} rows="3" style="width: 100%" placeholder="Nhập text để test rule..."></textarea>  
{#if testText}  
  <p>Match: {testResults.length ? testResults.join(', ') : '(không có)'}</p>  
{/if}  
  
<table>  
  <thead><tr><th>ID</th><th>Pattern</th><th>Type</th><th>Case</th><th>Score</th><th>Requires</th><th>Exclude</th><th>Hit</th></tr></thead>
  <tbody>  
    {#each rules as r}  
      <tr class:hit={testResults.includes(r.id)}>  
        <td>{r.id}</td><td class="mono">{r.pattern}</td><td>{r.type}</td>  
        <td>{r.case}</td><td>{r.score}</td><td>{r.requires || ''}</td>
        <td>{(r.exclude || []).join(', ')}</td>
        <td>{testResults.includes(r.id) ? '✓' : ''}</td>  
      </tr>  
    {/each}  
  </tbody>  
</table>  
  
<style>  
  table { border-collapse: collapse; width: 100%; margin-top: 12px; }  
  td, th { border: 1px solid #ccc; padding: 4px 8px; font-size: 13px; }  
  tr.hit { background: #dfd; }  
  .mono { font-family: monospace; }  
</style>  