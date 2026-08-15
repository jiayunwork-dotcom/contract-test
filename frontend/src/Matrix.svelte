<script>
  import { onMount } from 'svelte'

  let matrix = []
  let loading = false

  async function loadMatrix() {
    loading = true
    try {
      const res = await fetch('/api/matrix')
      if (res.ok) {
        matrix = await res.json()
      }
    } catch (e) {
      console.error('Failed to load matrix:', e)
    } finally {
      loading = false
    }
  }

  function getStatusColor(status) {
    switch (status) {
      case 'compatible': return '#48bb78'
      case 'incompatible': return '#f56565'
      default: return '#a0aec0'
    }
  }

  function getStatusText(status) {
    switch (status) {
      case 'compatible': return '✓'
      case 'incompatible': return '✗'
      default: return '?'
    }
  }

  // 获取所有唯一的Provider和Consumer
  $: providers = [...new Set(matrix.map(m => m.provider_name))].sort()
  $: consumers = [...new Set(matrix.map(m => m.consumer_name))].sort()

  // 获取每个Provider和Consumer的所有版本
  function getProviderVersions(provider) {
    return [...new Set(matrix.filter(m => m.provider_name === provider).map(m => m.provider_version))].sort()
  }

  function getConsumerVersions(consumer) {
    return [...new Set(matrix.filter(m => m.consumer_name === consumer).map(m => m.consumer_version))].sort()
  }

  // 获取特定组合的兼容性状态
  function getCompatibility(providerName, providerVersion, consumerName, consumerVersion) {
    const item = matrix.find(m => 
      m.provider_name === providerName && 
      m.provider_version === providerVersion && 
      m.consumer_name === consumerName && 
      m.consumer_version === consumerVersion
    )
    return item ? item.status : 'unverified'
  }

  onMount(() => {
    loadMatrix()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Compatibility Matrix</h2>
  </div>

  {#if loading}
    <div class="loading">Loading...</div>
  {:else if matrix.length === 0}
    <div class="card empty-state">
      <p>No compatibility data yet.</p>
      <p>Run a verification task to see results here.</p>
    </div>
  {:else}
    {#each providers as providerName}
      <div class="card matrix-section">
        <h3>Provider: {providerName}</h3>
        <div class="table-container">
          <table class="matrix-table">
            <thead>
              <tr>
                <th class="corner-cell">Consumer \ Provider</th>
                {#each getProviderVersions(providerName) as providerVersion}
                  <th class="provider-header">v{providerVersion}</th>
                {/each}
              </tr>
            </thead>
            <tbody>
              {#each consumers as consumerName}
                {#each getConsumerVersions(consumerName) as consumerVersion}
                  <tr>
                    <td class="consumer-cell">
                      <strong>{consumerName}</strong>
                      <span class="version-label">v{consumerVersion}</span>
                    </td>
                    {#each getProviderVersions(providerName) as providerVersion}
                      {@const status = getCompatibility(providerName, providerVersion, consumerName, consumerVersion)}
                      <td 
                        class="matrix-cell"
                        style="background: {getStatusColor(status)}20"
                        title="{consumerName} v{consumerVersion} → {providerName} v{providerVersion}: {status}"
                      >
                        <span class="status-indicator" style="background: {getStatusColor(status)}">
                          {getStatusText(status)}
                        </span>
                      </td>
                    {/each}
                  </tr>
                {/each}
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/each}

    <div class="card legend">
      <h3>Legend</h3>
      <div class="legend-items">
        <div class="legend-item">
          <span class="legend-box" style="background: #48bb78"></span>
          <span>Compatible (✓)</span>
        </div>
        <div class="legend-item">
          <span class="legend-box" style="background: #f56565"></span>
          <span>Incompatible (✗)</span>
        </div>
        <div class="legend-item">
          <span class="legend-box" style="background: #a0aec0"></span>
          <span>Unverified (?)</span>
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .page {
    max-width: 1400px;
  }

  .header {
    margin-bottom: 24px;
  }

  .header h2 {
    font-size: 24px;
    font-weight: 600;
    color: #2d3748;
  }

  .card {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    margin-bottom: 20px;
  }

  .card h3 {
    color: #2d3748;
    font-size: 16px;
    margin-bottom: 16px;
    padding-bottom: 12px;
    border-bottom: 1px solid #e2e8f0;
  }

  .empty-state {
    text-align: center;
    padding: 60px 20px;
    color: #718096;
  }

  .empty-state p {
    margin-bottom: 8px;
  }

  .matrix-section {
    overflow-x: auto;
  }

  .table-container {
    overflow-x: auto;
  }

  .matrix-table {
    width: 100%;
    border-collapse: collapse;
    min-width: 600px;
  }

  .matrix-table th,
  .matrix-table td {
    padding: 12px;
    text-align: center;
    border: 1px solid #e2e8f0;
  }

  .matrix-table th {
    background: #f7fafc;
    font-weight: 600;
    color: #4a5568;
    font-size: 14px;
  }

  .corner-cell {
    background: #edf2f7 !important;
    font-weight: 700 !important;
    text-align: left !important;
  }

  .provider-header {
    min-width: 100px;
  }

  .consumer-cell {
    text-align: left !important;
    background: #f7fafc;
    min-width: 180px;
  }

  .consumer-cell strong {
    display: block;
    color: #2d3748;
    font-size: 14px;
  }

  .version-label {
    font-size: 12px;
    color: #718096;
    font-weight: normal;
  }

  .matrix-cell {
    transition: all 0.2s;
  }

  .matrix-cell:hover {
    transform: scale(1.05);
    box-shadow: 0 2px 8px rgba(0,0,0,0.15);
  }

  .status-indicator {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    color: white;
    font-weight: bold;
    font-size: 16px;
  }

  .legend {
    margin-top: 20px;
  }

  .legend-items {
    display: flex;
    gap: 32px;
  }

  .legend-item {
    display: flex;
    align-items: center;
    gap: 8px;
    color: #4a5568;
    font-size: 14px;
  }

  .legend-box {
    width: 24px;
    height: 24px;
    border-radius: 4px;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }
</style>
