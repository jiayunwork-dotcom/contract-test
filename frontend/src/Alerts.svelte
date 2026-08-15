<script>
  import { onMount } from 'svelte'

  let alerts = []
  let loading = false

  async function loadAlerts() {
    loading = true
    try {
      const res = await fetch('/api/alerts')
      if (res.ok) {
        const data = await res.json()
        alerts = Array.isArray(data) ? data : []
      }
    } catch (e) {
      console.error('Failed to load alerts:', e)
    } finally {
      loading = false
    }
  }

  async function markAsRead(alertId) {
    try {
      await fetch(`/api/alerts/${alertId}/read`, { method: 'POST' })
      loadAlerts()
    } catch (e) {
      console.error('Failed to mark alert as read:', e)
    }
  }

  onMount(() => {
    loadAlerts()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Alerts Center</h2>
    <span class="alert-count">
      {alerts.filter(a => !a.is_read).length} unread
    </span>
  </div>

  {#if loading}
    <div class="loading">Loading...</div>
  {:else if alerts.length === 0}
    <div class="card empty-state">
      <p>No alerts yet.</p>
      <p>Breaking changes will appear here when detected.</p>
    </div>
  {:else}
    <div class="alerts-list">
      {#each alerts as alert}
        <div class="card alert-card {alert.is_read ? 'read' : 'unread'}">
          <div class="alert-header">
            <span class="alert-type">{alert.type}</span>
            <span class="alert-time">{new Date(alert.created_at).toLocaleString()}</span>
          </div>
          <h3>{alert.message}</h3>
          <div class="alert-details">
            <p><strong>Provider:</strong> {alert.provider_name} (v{alert.provider_version})</p>
            <p><strong>Consumer:</strong> {alert.consumer_name} (v{alert.consumer_version})</p>
          </div>
          {#if !alert.is_read}
            <button class="btn btn-secondary" on:click={() => markAsRead(alert.id)}>
              Mark as Read
            </button>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page {
    max-width: 1000px;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 24px;
  }

  .header h2 {
    font-size: 24px;
    font-weight: 600;
    color: #2d3748;
  }

  .alert-count {
    background: #fc8181;
    color: white;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 600;
  }

  .btn {
    padding: 8px 16px;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    font-size: 14px;
    font-weight: 500;
  }

  .btn-secondary {
    background: #e2e8f0;
    color: #2d3748;
  }

  .btn-secondary:hover {
    background: #cbd5e0;
  }

  .card {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    margin-bottom: 16px;
  }

  .alert-card.unread {
    border-left: 4px solid #f56565;
  }

  .alert-card.read {
    opacity: 0.7;
  }

  .empty-state {
    text-align: center;
    padding: 60px 20px;
    color: #718096;
  }

  .empty-state p {
    margin-bottom: 8px;
  }

  .alert-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .alert-type {
    background: #fed7d7;
    color: #742a2a;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
  }

  .alert-time {
    color: #a0aec0;
    font-size: 13px;
  }

  .alert-card h3 {
    color: #2d3748;
    font-size: 16px;
    margin-bottom: 12px;
  }

  .alert-details p {
    margin: 4px 0;
    font-size: 14px;
    color: #4a5568;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }
</style>
