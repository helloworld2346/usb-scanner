<script>  
  import { onMount } from 'svelte'  
  import { ListDrives, DeepAvailable, StartScan, CancelScan, PickDirectory } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let { ondone } = $props()  
  
  let drives = $state([])  
  let selected = $state([])  
  let deepOk = $state(false)  
  let scanning = $state(false)  
  let progress = $state({ total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0 })

  let pct = $derived.by(() => {
    const deepTotal = progress.deep_total || 0
    const work = progress.total + deepTotal
    const done = progress.scanned + (deepTotal - progress.deep_queue)
    return work ? Math.min(100, Math.round((done / work) * 100)) : 0
  })  
  
  onMount(async () => {  
    drives = (await ListDrives()) || []  
    deepOk = await DeepAvailable()  
    EventsOn('scan:progress', p => (progress = p))  
    EventsOn('scan:done', () => { scanning = false; ondone?.() })  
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
    progress = { total: 0, scanned: 0, deep_queue: 0, deep_total: 0, findings: 0 }
    await StartScan(selected)  
  }  
</script>  
  
<div class="card">  
  <div class="sec">&gt; CHON NGUON QUET</div>  
  {#each drives as d}  
    <label class="drv">  
      <input type="checkbox" checked={selected.includes(d)} onchange={() => toggleDrive(d)} />  
      <span class="mono">{d}</span>  
    </label>  
  {/each}  
  <button class="btn" onclick={pickDir}>+ THƯ MỤC...</button>
  
  {#if selected.length}  
    <div class="sec">&gt; SE QUET ({selected.length})</div>  
    {#each selected as s}  
      <div class="sel mono">  
        {s}  
        <button class="rm" onclick={() => (selected = selected.filter(x => x !== s))}>[x]</button>  
      </div>  
    {/each}  
  {/if}  
  
  <div class="sec">  
    &gt; DEEP SCAN  
    <span class:ok={deepOk} class="pill">{deepOk ? 'SAN SANG' : 'THIEU TOOLS'}</span>  
  </div>  
  
  {#if scanning || progress.total > 0}  
    <div class="barwrap">
      <div class="bar"><div class="fill" style="width:{pct}%"></div></div>
      <div class="barlabel">TIẾN ĐỘ {pct}% · DEEP QUEUE: {progress.deep_queue}</div>
      <div class="stats">
        FILES: {progress.scanned}/{progress.total} |
        FOUND: <span class:hit={progress.findings > 0}>{progress.findings}</span>
      </div>
    </div>  
  {/if}  
  
  {#if scanning}  
    <button class="danger" onclick={CancelScan}>[!] DỪNG QUÉT</button>
  {:else}  
    <button class="primary" disabled={!selected.length} onclick={start}>&gt; BẮT ĐẦU QUÉT_</button>
  {/if}  
</div>  
  
<style>  
  .sec { color: var(--khaki); font-weight: 700; margin: 16px 0 8px; letter-spacing: 1px; }
  .sec:first-child { margin-top: 0; }  
  .mono { font-family: var(--mono); }  
  .drv { display: block; padding: 4px 0; color: var(--ink); }  
  .drv input { accent-color: var(--khaki); }
  .sel { padding: 3px 0; color: var(--ink); font-size: 12px; }  
  .rm { background: none; border: 0; color: var(--red); font-family: var(--mono); }  
  .pill { font-size: 11px; padding: 2px 8px; border: 1px solid var(--red); color: var(--red); }
  .pill.ok { border-color: var(--green); color: var(--green); }  
  .barwrap { margin-top: 16px; }
  .bar { height: 16px; border: 2px solid var(--khaki); background: #1e2118; padding: 2px; }
  .fill {
    height: 100%;
    background: repeating-linear-gradient(90deg, var(--khaki) 0 8px, transparent 8px 12px);
    transition: width 0.3s;
  }
  .barlabel { font-size: 11px; color: var(--muted); margin-top: 4px; letter-spacing: 1px; }
  .stats { color: var(--muted); margin-top: 6px; font-size: 12px; }
  .stats .hit, .stats span.hit { color: var(--red); font-weight: 700; }
  .btn {  
    display: inline-block; margin-top: 8px; padding: 9px 18px;
    background: transparent; border: 1px solid var(--olive); color: var(--khaki);
    font-size: 13px; letter-spacing: 1px;  
  }  
  .btn:hover { background: rgba(201, 180, 88, 0.1); }
  .primary {
    width: 100%; padding: 12px; border: 2px solid var(--khaki);
    background: var(--khaki); color: #2b2f23; font-weight: 700; cursor: pointer;
  }
  .primary:disabled { opacity: 0.4; cursor: not-allowed; }
  .danger {
    width: 100%; padding: 12px; border: 2px solid var(--red);
    background: var(--red); color: #fff; font-weight: 700; cursor: pointer;
  }
</style>  