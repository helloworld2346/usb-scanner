<script>  
  import { onMount } from 'svelte'  
  import { ListDrives, DeepAvailable, StartScan, CancelScan, PickDirectory } from '../../wailsjs/go/main/App'  
  import { EventsOn } from '../../wailsjs/runtime/runtime'  
  
  let { ondone } = $props()  
  
  let drives = $state([])  
  let selected = $state([])  
  let deepOk = $state(false)  
  let scanning = $state(false)  
  let progress = $state({ total: 0, scanned: 0, deep_queue: 0, findings: 0 })  
  
  let pct = $derived(progress.total ? Math.round((progress.scanned / progress.total) * 100) : 0)  
  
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
  function remove(p) { selected = selected.filter(x => x !== p) }  
  
  async function start() {  
    if (!selected.length || scanning) return  
    scanning = true  
    progress = { total: 0, scanned: 0, deep_queue: 0, findings: 0 }  
    await StartScan(selected)  
  }  
  async function cancel() { await CancelScan(); scanning = false }  
</script>  
  
<div class="stats">  
  <div class="stat">  
    <div class="stat-num">{progress.scanned}<span class="dim">/{progress.total}</span></div>  
    <div class="stat-lbl">Đã quét</div>  
  </div>  
  <div class="stat">  
    <div class="stat-num">{progress.deep_queue}</div>  
    <div class="stat-lbl">Deep queue</div>  
  </div>  
  <div class="stat">  
    <div class="stat-num accent">{progress.findings}</div>  
    <div class="stat-lbl">Findings</div>  
  </div>  
  <div class="stat">  
    <div class="stat-num"><span class="pill" class:ok={deepOk}>{deepOk ? 'OCR ✓' : 'OCR ✗'}</span></div>  
    <div class="stat-lbl">Deep scan</div>  
  </div>  
</div>  
  
<div class="bar"><div class="fill" class:run={scanning} style="width:{pct}%"></div></div>  
  
<div class="card">  
  <h3>Phạm vi quét</h3>  
  <div class="scope">  
    <div>  
      <p class="lbl">Ổ đĩa</p>  
      {#each drives as d}  
        <label><input type="checkbox" checked={selected.includes(d)} onchange={() => toggleDrive(d)} /> {d}</label>  
      {:else}  
        <p class="muted">Không phát hiện ổ đĩa</p>  
      {/each}  
    </div>  
    <div>  
      <p class="lbl">Thư mục</p>  
      <button class="pick" onclick={pickDir}>+ Chọn thư mục…</button>  
    </div>  
  </div>  
  
  {#if selected.length}  
    <div class="chips">  
      {#each selected as s}  
        <span class="chip"><span class="mono">{s}</span><button onclick={() => remove(s)}>×</button></span>  
      {/each}  
    </div>  
  {/if}  
  
  <div class="actions">  
    {#if !scanning}  
      <button class="primary" disabled={!selected.length} onclick={start}>Bắt đầu quét</button>  
    {:else}  
      <button class="danger" onclick={cancel}>Hủy quét</button>  
    {/if}  
  </div>  
</div>  
  
<style>  
  .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 14px; margin-bottom: 16px; }  
  .stat { background: #fff; border: 1px solid #e4e7ec; border-radius: 10px; padding: 16px 18px; }  
  .stat-num { font-size: 26px; font-weight: 700; }  
  .stat-num.accent { color: #c0392b; }  
  .dim { font-size: 15px; color: #98a2b3; font-weight: 500; }  
  .stat-lbl { font-size: 12px; color: #667; text-transform: uppercase; letter-spacing: 0.5px; margin-top: 4px; }  
  .pill { font-size: 13px; padding: 3px 12px; border-radius: 10px; background: #fdecea; color: #c0392b; }  
  .pill.ok { background: #e8f8ef; color: #27ae60; }  
  
  .bar { height: 8px; background: #e4e7ec; border-radius: 4px; overflow: hidden; margin-bottom: 20px; }  
  .fill { height: 100%; background: #2f6fed; transition: width 0.3s; }  
  .fill.run { background: linear-gradient(90deg, #2f6fed, #6ea8ff); }  
  
  .card { background: #fff; border: 1px solid #e4e7ec; border-radius: 10px; padding: 20px 22px; }  
  h3 { margin: 0 0 14px; font-size: 15px; }  
  .scope { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }  
  .lbl { font-size: 12px; color: #667; text-transform: uppercase; letter-spacing: 0.5px; margin: 0 0 8px; }  
  label { display: block; margin: 5px 0; }  
  .muted { color: #98a2b3; font-size: 13px; }  
  .pick { padding: 8px 16px; border: 1px dashed #2f6fed; color: #2f6fed; background: #f5f8ff; border-radius: 6px; cursor: pointer; }  
  
  .chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 16px; }  
  .chip { display: inline-flex; align-items: center; gap: 6px; background: #eef2f8; border-radius: 6px; padding: 4px 8px; }  
  .chip button { border: 0; background: none; color: #c0392b; font-size: 15px; cursor: pointer; padding: 0; }  
  .mono { font-family: monospace; font-size: 12px; }  
  
  .actions { margin-top: 20px; display: flex; justify-content: flex-end; }  
  .primary { padding: 11px 32px; border: 0; border-radius: 8px; background: #c0392b; color: #fff; font-size: 15px; font-weight: 600; cursor: pointer; }  
  .primary:disabled { background: #d5a49e; cursor: not-allowed; }  
  .danger { padding: 11px 32px; border: 0; border-radius: 8px; background: #7f8c8d; color: #fff; font-size: 15px; font-weight: 600; cursor: pointer; }  
</style>  