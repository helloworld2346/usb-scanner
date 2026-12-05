<script>
  import { onMount } from 'svelte'
  import { GetConfig, SaveConfig } from '../../wailsjs/go/main/App'
  import NumberInput from '../components/NumberInput.svelte'

  let cfg = $state(null)
  let msg = $state('')
  let msgType = $state('')
  let saving = $state(false)
  let loading = $state(true)

  onMount(async () => {
    try {
      cfg = await GetConfig()
      if (!cfg) {
        msg = 'Không tải được cấu hình từ ứng dụng.'
        msgType = 'error'
      }
    } catch (e) {
      msg = 'Lỗi tải cài đặt: ' + e
      msgType = 'error'
    } finally {
      loading = false
    }
  })

  async function save() {
    saving = true
    msg = ''
    msgType = ''
    try {
      await SaveConfig(cfg)
      msg = 'Đã lưu cài đặt. Lần quét tiếp theo sẽ áp dụng thay đổi.'
      msgType = 'success'
    } catch (e) {
      msg = 'Lỗi: ' + e
      msgType = 'error'
    } finally {
      saving = false
    }
  }

</script>

{#if loading}
  <section class="settings-card loading-card"><p class="msg">Đang tải cài đặt…</p></section>
{:else if cfg}
  <section class="settings-card">
    <div class="page-head">
      <div class="title-mark" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7Z" />
          <path d="m19.4 15 .1.1a1.8 1.8 0 0 1-2.5 2.5l-.1-.1a1.8 1.8 0 0 0-3 .8v.2a1.8 1.8 0 0 1-3.6 0v-.2a1.8 1.8 0 0 0-3-.8l-.1.1a1.8 1.8 0 1 1-2.5-2.5l.1-.1a1.8 1.8 0 0 0-.8-3H4a1.8 1.8 0 0 1 0-3.6h.2a1.8 1.8 0 0 0 .8-3l-.1-.1a1.8 1.8 0 1 1 2.5-2.5l.1.1a1.8 1.8 0 0 0 3-.8V2a1.8 1.8 0 0 1 3.6 0v.2a1.8 1.8 0 0 0 3 .8l.1-.1a1.8 1.8 0 1 1 2.5 2.5l-.1.1a1.8 1.8 0 0 0 .8 3h.2a1.8 1.8 0 0 1 0 3.6H20a1.8 1.8 0 0 0-.6 2.9Z" />
        </svg>
      </div>
      <div>
        <h2>Cài đặt</h2>
        <p>Tuỳ chỉnh cách ứng dụng quét và phân loại tài liệu.</p>
      </div>
    </div>

    <div class="grid">
      <div class="field">
        <label for="scan-mode">Chế độ quét</label>
        <select id="scan-mode" bind:value={cfg.Scan.Mode}>
          <option value="audit">Audit — phát hiện vi phạm</option>
          <option value="inventory">Inventory — kiểm kê</option>
        </select>
        <small>Chọn mục tiêu chính của lượt quét.</small>
      </div>
      <div class="field">
        <label for="min-score">Điểm tối thiểu</label>
        <NumberInput id="min-score" bind:value={cfg.Rules.MinScore} min={0} label="Điểm tối thiểu" />
        <small>Để 0 dùng mức mặc định theo chế độ.</small>
      </div>
      <div class="field">
        <label for="worker-count">Số worker</label>
        <NumberInput id="worker-count" bind:value={cfg.Scan.Workers} min={1} label="Số worker" />
        <small>Số tác vụ xử lý song song.</small>
      </div>
      <div class="field">
        <label for="max-file-size">Dung lượng tệp tối đa (MB)</label>
        <NumberInput id="max-file-size" bind:value={cfg.Scan.MaxFileSizeMB} min={1} label="Dung lượng tệp tối đa" />
        <small>Tệp lớn hơn mức này sẽ được bỏ qua.</small>
      </div>
      <div class="field">
        <label for="scan-scope">Phạm vi quét</label>
        <select id="scan-scope" bind:value={cfg.Scan.ScanScope}>
          <option value="first_page">Chỉ trang đầu</option>
          <option value="header_footer">Trang đầu và trang cuối</option>
          <option value="full">Full — toàn bộ trang</option>
        </select>
        <small>Áp dụng khi trích xuất nội dung PDF/OCR.</small>
      </div>
      <div class="field">
        <label for="case-filter">Mức độ mật</label>
        <select id="case-filter" bind:value={cfg.Rules.Case}>
          <option value="ALL">Tất cả mức độ</option>
          <option value="MAT">Mật</option>
          <option value="TOI_MAT">Tối mật</option>
          <option value="TUYET_MAT">Tuyệt mật</option>
        </select>
        <small>Chỉ áp dụng quy tắc đến mức đã chọn.</small>
      </div>
    </div>

    <div class="options">
      <div class="section-title">
        <strong>Nội dung quét</strong>
        <span>Tuỳ chọn tệp sẽ được đưa vào danh sách.</span>
      </div>
      <div class="checks">
        <label class="check-card">
          <input type="checkbox" bind:checked={cfg.Scan.IncludeHidden} />
          <span class="check-copy"><strong>Quét tệp ẩn</strong><small>Bao gồm tệp và thư mục ẩn.</small></span>
        </label>
        <label class="check-card">
          <input type="checkbox" bind:checked={cfg.Scan.IncludeTemp} />
          <span class="check-copy"><strong>Quét tệp tạm</strong><small>Bao gồm tệp tạm và bản sao lưu.</small></span>
        </label>
      </div>
    </div>

    <div class="footer">
      {#if msg}<p class="msg" class:success={msgType === 'success'} class:error={msgType === 'error'}>{msg}</p>{/if}
      <div class="save-area">
        <button class="btn primary" onclick={save} disabled={saving}>
          {#if saving}<span class="spinner"></span>{/if}
          {saving ? 'Đang lưu…' : 'Lưu cài đặt'}
        </button>
        <small>Thay đổi ảnh hưởng đến kết quả sẽ làm checkpoint mất hiệu lực; lượt quét sau sẽ quét lại toàn bộ.</small>
      </div>
    </div>
  </section>
{:else}
  <section class="settings-card error-card">
    <h2>Cài đặt</h2>
    <p class="msg error">{msg || 'Không thể tải cấu hình.'}</p>
  </section>
{/if}

<style>
  .settings-card {
    padding: 24px;
    background: var(--card);
    border: 1px solid var(--border);
    border-radius: 14px;
    box-shadow: var(--shadow);
  }
  .page-head { display: flex; align-items: center; gap: 14px; margin-bottom: 24px; }
  .title-mark {
    display: grid; width: 44px; height: 44px; flex: 0 0 44px;
    place-items: center; border-radius: 12px;
    background: var(--accent-soft); color: var(--accent);
  }
  .title-mark svg { width: 22px; height: 22px; }
  h2 { margin: 0; color: var(--text); font-size: 20px; font-weight: 800; letter-spacing: -0.3px; }
  .page-head p { margin: 4px 0 0; color: var(--muted); font-size: 13px; }
  .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 20px 24px; }
  .field { display: flex; min-width: 0; flex-direction: column; gap: 7px; }
  .field > label { color: var(--text); font-size: 13px; font-weight: 700; }
  .field small, .section-title span, .check-copy small { color: var(--muted); font-size: 11px; line-height: 1.45; }
  .field select {
    width: 100%; height: 42px; padding: 0 36px 0 12px;
    border: 1px solid var(--border); border-radius: 9px;
    background-color: #f8fafc; color: var(--text);
    font: inherit; font-size: 13px; outline: none;
    transition: border-color 0.15s, box-shadow 0.15s;
  }
  .field select:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
  .options { margin-top: 26px; padding-top: 20px; border-top: 1px solid var(--border); }
  .section-title { display: flex; align-items: baseline; gap: 10px; margin-bottom: 12px; }
  .section-title strong { color: var(--text); font-size: 13px; }
  .checks { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
  .check-card {
    display: flex; align-items: flex-start; gap: 11px; padding: 13px 14px;
    border: 1px solid var(--border); border-radius: 10px; background: #fff;
    cursor: pointer; transition: border-color 0.15s, background 0.15s;
  }
  .check-card:hover { border-color: #cbd5e1; background: #f8fafc; }
  .check-card input { width: 16px; height: 16px; margin: 2px 0 0; accent-color: var(--accent); }
  .check-copy { display: flex; flex-direction: column; gap: 3px; }
  .check-copy strong { color: var(--text); font-size: 12px; }
  .footer { display: flex; min-height: 42px; align-items: center; justify-content: space-between; gap: 16px; margin-top: 22px; }
  .save-area { display: flex; flex-direction: column; align-items: flex-end; gap: 6px; }
  .save-area small { max-width: 360px; color: var(--muted); font-size: 10px; line-height: 1.4; text-align: right; }
  .msg { margin: 0; color: var(--muted); font-size: 12px; }
  .msg.success { color: #15803d; }
  .msg.error { color: var(--red); }
  .btn.primary {
    display: inline-flex; min-width: 142px; height: 42px; align-items: center; justify-content: center; gap: 8px;
    padding: 0 18px; border-radius: 9px; background: var(--accent); color: #fff;
    font-size: 13px; font-weight: 700; box-shadow: 0 2px 4px rgba(15, 23, 42, 0.12);
  }
  .btn.primary:hover:not(:disabled) { background: var(--accent-hover); transform: translateY(-1px); }
  .btn.primary:disabled { cursor: wait; opacity: 0.65; }
  .spinner { width: 14px; height: 14px; border: 2px solid rgba(255,255,255,.4); border-top-color: #fff; border-radius: 50%; animation: spin .7s linear infinite; }
  .loading-card { min-height: 140px; display: grid; place-items: center; }
  .error-card h2 { margin-bottom: 12px; }
  @keyframes spin { to { transform: rotate(360deg); } }
  @media (max-width: 760px) {
    .settings-card { padding: 18px; }
    .grid { gap: 16px; }
  }
  @media (max-width: 560px) {
    .grid, .checks { grid-template-columns: 1fr; }
    .section-title { align-items: flex-start; flex-direction: column; gap: 3px; }
    .footer { align-items: stretch; flex-direction: column-reverse; }
    .save-area { align-items: stretch; }
    .save-area small { max-width: none; text-align: left; }
    .btn.primary { width: 100%; }
  }
</style>
