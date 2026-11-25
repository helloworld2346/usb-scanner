<script>  
  import { onMount, createEventDispatcher } from 'svelte'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  import { StartScan, CancelScan, ListDrives, DeepAvailable, GetConfig, PickDirectory } from '../../wailsjs/go/main/App'  
  
  const dispatch = createEventDispatcher()  
  
  let drives = []  
  let selected = []  
  let deepOk = false  
  let cfg = null  
  let running = false  
  let progress = { total: 0, scanned: 0, deep_queue: 0, findings: 0, done: false }  
  let customPath = ''  
  
  onMount(async () => {  
    drives = await ListDrives()  
    deepOk = await DeepAvailable()  
    cfg = await GetConfig()  
    EventsOn('scan:progress', p => (progress = p))  
    EventsOn('scan:done', d => {  
      running = false  
      dispatch('done', d)  
    })  
    EventsOn('scan:error', e => console.error('scan:error', e))  
  })  
  
  function toggle(d) {  
    selected = selected.includes(d) ? selected.filter(x => x !== d) : [...selected, d]  
  }  
  
  async function pickDir() {  
    const dir = await PickDirectory()  
    if (dir && !selected.includes(dir)) selected = [...selected, dir]  
  }  
  
  function removeSel(d) {  
    selected = selected.filter(x => x !== d)  
  }  
  
  async function start() {  
    const roots = customPath ? [...selected, customPath] : selected  
    if (!roots.length) return alert('Chọn ổ đĩa hoặc thư mục')  
    running = true  
    progress = { total: 0, scanned: 0, deep_queue: 0, findings: 0, done: false }  
    await StartScan(roots)  
  }  
</script>  
  
<h2>Quét</h2>  
  
{#if !deepOk}  
  <p class="warn">Thiếu tools (tesseract/pdftoppm) — file scan sẽ không OCR.</p>  
{/if}  
  
{#if cfg}  
  <p>Mode: <b>{cfg.scan.mode}</b> | Case: <b>{cfg.rules.case}</b> | Scope: <b>{cfg.scan.scan_scope}</b></p>  
{/if}  
  
<h3>Ổ đĩa</h3>  
{#each drives as d}  
  <label><input type="checkbox" checked={selected.includes(d)} on:change={() => toggle(d)} /> {d}</label>  
{/each}  
  
<h3>Thư mục</h3>  
<div class="row">  
  <input bind:value={customPath} placeholder="/path/to/folder" style="width: 400px" />  
  <button on:click={pickDir}>Chọn thư mục...</button>  
</div>  
  
{#if selected.length}  
  <ul class="sel-list">  
    {#each selected as s}  
      <li class="mono">{s} <button class="rm" on:click={() => removeSel(s)}>x</button></li>  
    {/each}  
  </ul>  
{/if}  
  
<div style="margin-top: 16px">  
  {#if running}  
    <button on:click={CancelScan}>Hủy</button>  
  {:else}  
    <button on:click={start}>Quét</button>  
  {/if}  
</div>  
  
{#if running || progress.scanned > 0}  
  <div class="bar"><div class="fill" style="width: {progress.total ? (progress.scanned / progress.total) * 100 : 0}%"></div></div>  
  <p>{progress.scanned}/{progress.total} file | deep queue: {progress.deep_queue} | findings: {progress.findings}</p>  
{/if}  
  
<style>  
  .warn { color: #b00; font-weight: bold; }  
  .bar { height: 12px; background: #eee; margin-top: 12px; }  
  .fill { height: 100%; background: #2a7; transition: width 0.3s; }  
  label { display: block; margin: 4px 0; }  
  .row { display: flex; gap: 8px; }  
  .sel-list { margin: 8px 0; padding-left: 16px; }  
  .mono { font-family: monospace; font-size: 12px; }  
  .rm { margin-left: 8px; }  
</style>  