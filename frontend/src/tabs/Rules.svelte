<script>  
  import { onMount } from 'svelte'  
  
  let rules = []  
  let testText = ''  
  let testResults = []  
  
  onMount(async () => {  
    // đọc rules/default.json qua fetch từ embedded assets hoặc binding sau này;  
    // tạm fetch file tĩnh  
    try {  
      const res = await fetch('/rules/default.json')  
      const data = await res.json()  
      rules = data.rules || []  
    } catch { rules = [] }  
  })  
  
  function testRule(r) {  
    if (!testText) return false  
    try {  
      const pattern = r.is_regex
        ? r.pattern
        : r.pattern.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      const re = new RegExp(pattern, `${r.case_sensitive ? '' : 'i'}g`)
      const textRunes = Array.from(testText)
      for (const match of testText.matchAll(re)) {
        const start = Array.from(testText.slice(0, match.index)).length
        const end = start + Array.from(match[0]).length
        const snippet = textRunes.slice(Math.max(0, start - 30), end + 30).join('')
        const excluded = (r.exclude || []).some((term) =>
          r.case_sensitive
            ? snippet.includes(term)
            : snippet.toLowerCase().includes(term.toLowerCase())
        )
        if (!excluded) return true
      }
      return false
    } catch { return false }  
  }  
  
  $: testResults = testText ? rules.filter(testRule).map(r => r.id) : []  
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