<script>
  let {
    value = $bindable(0),
    min,
    max,
    step = 1,
    disabled = false,
    label = 'Giá trị',
    id
  } = $props()

  function adjust(direction) {
    const current = Number(value)
    const next = (Number.isFinite(current) ? current : 0) + direction * step
    value = Math.min(max ?? Infinity, Math.max(min ?? -Infinity, next))
  }

  function normalize() {
    const current = Number(value)
    if (!Number.isFinite(current)) {
      value = min ?? 0
      return
    }
    value = Math.min(max ?? Infinity, Math.max(min ?? -Infinity, current))
  }
</script>

<div class="number-field">
  <input
    type="number"
    bind:value
    {id}
    {min}
    {max}
    {step}
    {disabled}
    aria-label={label}
    onchange={normalize}
  />
  <div class="stepper">
    <button
      type="button"
      aria-label={`${label} giảm`}
      disabled={disabled || (min != null && Number(value) <= min)}
      onclick={() => adjust(-1)}
    >−</button>
    <button
      type="button"
      aria-label={`${label} tăng`}
      disabled={disabled || (max != null && Number(value) >= max)}
      onclick={() => adjust(1)}
    >+</button>
  </div>
</div>

<style>
  .number-field {
    display: flex;
    align-items: stretch;
    min-width: 0;
    height: 42px;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 9px;
    background: #f8fafc;
    transition: border-color 0.15s, box-shadow 0.15s;
  }

  .number-field:focus-within {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--accent-soft);
  }

  input {
    flex: 1;
    width: 0;
    min-width: 0;
    padding: 0 12px;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    font-size: 13px;
  }

  input::-webkit-inner-spin-button,
  input::-webkit-outer-spin-button {
    margin: 0;
    appearance: none;
  }

  input[type='number'] {
    appearance: textfield;
  }

  .stepper {
    display: flex;
    align-items: center;
    gap: 3px;
    padding: 4px;
    border-left: 1px solid var(--border);
    background: #f1f5f9;
  }

  button {
    display: grid;
    width: 28px;
    height: 30px;
    place-items: center;
    border-radius: 6px;
    background: transparent;
    color: var(--muted);
    font-size: 17px;
    line-height: 1;
  }

  button:hover:not(:disabled) {
    background: #fff;
    color: var(--accent);
  }

  button:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }
</style>
