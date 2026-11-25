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
  
<div class="grid">  
  <div class="card">  
    <h3>Phạm vi quét</h3>  
    <p class="lbl">Ổ đĩa</p>  
    {#each drives as d}  
      <label><input type="checkbox" checked={selected.includes(d)} onchange={() => toggleDrive(d)} /> {d}</label>  
    {:else}  
      <p class="muted">Không phát hiện ổ đĩa</p>  
    {/each}  
    <p class="lbl">Thư mục</p>  
    <button class="pick" onclick={pickDir}>+ Chọn thư mục…</button>  
    <ul class="sel">  
      {#each selected as s}  
        <li><span class="mono">{s}</span><button class="rm" onclick={() => remove(s)}>×</button></li>  
      {/each}  
    </ul>  
  </div>  
  
  <div class="card">  
    <h3>Trạng thái</h3>  
    <div class="stat"><span>Deep scan (OCR)</span>  
      <span class="pill" class:ok={deepOk}>{deepOk ? 'Sẵn sàng' : 'Không có tools'}</span>  
    </div>  
    <div class="stat"><span>Tiến độ</span><b>{progress.scanned}/{progress.total}</b></div>  
    <div class="stat"><span>Deep queue</span><b>{progress.deep_queue}</b></div>  
    <div class="stat"><span>Findings</span><b>{progress.findings}</b></div>  
    <div class="bar"><div class="fill" style="width:{pct}%"></div></div>  
    <div class="pct">{pct}%</div>  
    {#if !scanning}  
      <button class="primary" disabled={!selected.length} onclick={start}>Bắt đầu quét</button>  
    {:else}  
      <button class="danger" onclick={cancel}>Hủy quét</button>  
    {/if}  
  </div>  
</div>  
  
<style>  
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }  
  .card { background: #fff; border: 1px solid #e4e7ec; border-radius: 10px; padding: 18px 20px; }  
  h3 { margin: 0 0 12px; font-size: 15px; }  
  .lbl { font-size: 12px; color: #667; text-transform: uppercase; letter-spacing: 0.5px; margin: 14px 0 6px; }  
  label { display: block; margin: 5px 0; font-size: 14px; }  
  .muted { color: #98a2b3; font-size: 13px; }  
  .pick { padding: 7px 14px; border: 1px dashed #2f6fed; color: #2f6fed; background: #f5f8ff; border-radius: 6px; cursor: pointer; }  
  .sel { margin: 10px 0 0; padding: 0; list-style: none; }  
  .sel li { display: flex; justify-content: space-between; align-items: center; padding: 5px 8px; background: #f4f6fa; border-radius: 6px; margin-bottom: 4px; }  
  .mono { font-family: monospace; font-size: 12px; overflow: hidden; text-overflow: ellipsis; }  
  .rm { border: 0; background: none; color: #c0392b; font-size: 16px; cursor: pointer; }  
  .stat { display: flex; justify-content: space-between; padding: 7px 0; font-size: 14px; border-bottom: 1px solid #f0f2f5; }  
  .pill { font-size: 12px; padding: 2px 10px; border-radius: 10px; background: #fdecea; color: #c0392b; }  
  .pill.ok { background: #e8f8ef; color: #27ae60; }  
  .bar { height: 10px; background: #eef1f6; border-radius: 5px; margin-top: 16px; overflow: hidden; }  
  .fill { height: 100%; background: #2f6fed; transition: width 0.3s; }  
  .pct { text-align: right; font-size: 12px; color: #667; margin: 4px 0 14px; }  
  .primary { width: 100%; padding: 11px; border: 0; border-radius: 8px; background: #2f6fed; color: #fff; font-size: 15px; font-weight: 600; cursor: pointer; }  
  .primary:disabled { background: #b9c6e4; cursor: not-allowed; }  
  .danger { width: 100%; padding: 11px; border: 0; border-radius: 8px; background: #c0392b; color: #fff; font-size: 15px; font-weight: 600; cursor: pointer; }  
</style>  