<script>
  import { onMount } from 'svelte'
  import { GetConfig, SaveConfig } from '../../wailsjs/go/main/App'

  let cfg = $state(null)
  let msg = $state('')
  let saving = $state(false)

  onMount(async () => {
    cfg = await GetConfig()
  })

  async function save() {
    saving = true
    msg = ''
    try {
      await SaveConfig(cfg)
      msg = 'Đã lưu. Thay đổi config sẽ làm checkpoint mất hiệu lực — lần quét sau quét lại toàn bộ.'
    } catch (e) {
      msg = 'Lỗi: ' + e
    } finally {
      saving = false
    }
  }
</script>

{#if cfg}
  <div class="card">
    <h2>Cài đặt</h2>

    <div class="grid">
      <label>Chế độ
        <select bind:value={cfg.scan.mode}>
          <option value="audit">audit — phát hiện vi phạm</option>
          <option value="inventory">inventory — kiểm kê</option>
        </select>
      </label>
      <label>Min score (0 = mặc định theo mode)
        <input type="number" bind:value={cfg.rules.min_score} />
      </label>
      <label>Số worker
        <input type="number" bind:value={cfg.scan.workers} />
      </label>
      <label>Max file size (MB)
        <input type="number" bind:value={cfg.scan.max_file_size_mb} />
      </label>
      <label>Scan scope
        <select bind:value={cfg.scan.scan_scope}>
          <option value="header">header — chỉ đầu/cuối trang</option>
          <option value="full">full — toàn bộ trang</option>
        </select>
      </label>
      <label>Case filter
        <select bind:value={cfg.rules.case}>
          <option value="ALL">Tất cả</option>
          <option value="MAT">MẬT</option>
          <option value="TOI_MAT">TỐI MẬT</option>
          <option value="TUYET_MAT">TUYỆT MẬT</option>
        </select>
      </label>
    </div>

    <div class="checks">
      <label><input type="checkbox" bind:checked={cfg.scan.include_hidden} /> Quét file ẩn</label>
      <label><input type="checkbox" bind:checked={cfg.scan.include_temp} /> Quét file tạm</label>
    </div>

    {#if msg}<p class="msg">{msg}</p>{/if}
    <button class="btn primary" onclick={save} disabled={saving}>Lưu cài đặt</button>
  </div>
{/if}

<style>
  .card { background: var(--card); border: 1px solid var(--border); border-radius: 14px; padding: 22px; }
  h2 { margin: 0 0 16px; font-size: 16px; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  label { display: flex; flex-direction: column; gap: 4px; font-size: 12px; font-weight: 600; color: var(--muted); }
  input[type="number"], select { padding: 9px 12px; border: 1px solid var(--border); border-radius: 10px; font-size: 13px; background: #f8fafc; }
  .checks { display: flex; gap: 20px; margin: 16px 0; }
  .checks label { flex-direction: row; align-items: center; gap: 6px; }
  .msg { font-size: 13px; color: var(--amber); margin: 12px 0; }
  .btn.primary { background: var(--accent); color: #fafafa; padding: 10px 20px; font-weight: 600; }
</style>
