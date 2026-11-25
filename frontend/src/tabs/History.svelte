<script>  
  import { onMount } from 'svelte'  
  import { ListReports, GetConfig } from '../../wailsjs/go/main/App'  
  
  let reports = []  
  let cfg = null  
  
  onMount(async () => {  
    reports = (await ListReports()) || []  
    cfg = await GetConfig()  
  })  
</script>  
  
<h2>Lịch sử</h2>  
{#if reports.length === 0}<p>Chưa có report.</p>{/if}  
<ul>  
  {#each reports as r}<li class="mono">{r}</li>{/each}  
</ul>  
  
<h2>Cài đặt (config.yaml)</h2>  
{#if cfg}  
  <pre>{JSON.stringify(cfg, null, 2)}</pre>  
{/if}  
  
<style>  
  .mono { font-family: monospace; font-size: 12px; }  
  pre { background: #f5f5f5; padding: 12px; font-size: 12px; overflow: auto; }  
</style>  