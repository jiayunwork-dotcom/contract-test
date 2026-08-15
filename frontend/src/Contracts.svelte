<script>
  import { onMount } from 'svelte'

  let contracts = []
  let loading = false
  let showForm = false

  let newContract = {
    consumer_name: '',
    consumer_version: '',
    provider_name: '',
    content: {
      interactions: [{
        description: '',
        request: { method: 'GET', path: '', headers: {}, body: null },
        response: { status: 200, headers: {}, body: null, matchers: null }
      }]
    }
  }

  async function loadContracts() {
    loading = true
    try {
      const res = await fetch('/api/contracts')
      contracts = await res.json()
    } catch (e) {
      console.error('Failed to load contracts:', e)
    }
    loading = false
  }

  function addInteraction() {
    newContract.content.interactions.push({
      description: '',
      request: { method: 'GET', path: '', headers: {}, body: null },
      response: { status: 200, headers: {}, body: null, matchers: null }
    })
  }

  function removeInteraction(index) {
    newContract.content.interactions.splice(index, 1)
  }

  async function createContract() {
    try {
      await fetch('/api/contracts', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newContract)
      })
      showForm = false
      newContract = {
        consumer_name: '',
        consumer_version: '',
        provider_name: '',
        content: {
          interactions: [{
            description: '',
            request: { method: 'GET', path: '', headers: {}, body: null },
            response: { status: 200, headers: {}, body: null, matchers: null }
          }]
        }
      }
      loadContracts()
    } catch (e) {
      console.error('Failed to create contract:', e)
    }
  }

  onMount(() => {
    loadContracts()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Contracts</h2>
    <button class="btn btn-primary" on:click={() => showForm = !showForm}>
      + Upload Contract
    </button>
  </div>

  {#if showForm}
    <div class="card form-card">
      <h3>New Contract</h3>
      <div class="form-row">
        <div class="form-group">
          <label>Consumer Name</label>
          <input type="text" bind:value={newContract.consumer_name} />
        </div>
        <div class="form-group">
          <label>Consumer Version</label>
          <input type="text" bind:value={newContract.consumer_version} />
        </div>
      </div>
      <div class="form-group">
        <label>Provider Name</label>
        <input type="text" bind:value={newContract.provider_name} />
      </div>

      <h4 style="margin-top: 20px;">Interactions</h4>
      {#each newContract.content.interactions as interaction, i}
        <div class="interaction-card">
          <div class="interaction-header">
            <span>Interaction {i + 1}</span>
            {#if newContract.content.interactions.length > 1}
              <button class="btn btn-danger" on:click={() => removeInteraction(i)}>Remove</button>
            {/if}
          </div>
          <div class="form-group">
            <label>Description</label>
            <input type="text" bind:value={interaction.description} />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>Method</label>
              <select bind:value={interaction.request.method}>
                <option value="GET">GET</option>
                <option value="POST">POST</option>
                <option value="PUT">PUT</option>
                <option value="DELETE">DELETE</option>
              </select>
            </div>
            <div class="form-group">
              <label>Path</label>
              <input type="text" bind:value={interaction.request.path} placeholder="/api/resource" />
            </div>
          </div>
          <div class="form-group">
            <label>Expected Status</label>
            <input type="number" bind:value={interaction.response.status} />
          </div>
        </div>
      {/each}
      <button class="btn btn-secondary" on:click={addInteraction} style="margin-top: 10px;">
        + Add Interaction
      </button>

      <div class="form-actions" style="margin-top: 20px;">
        <button class="btn btn-secondary" on:click={() => showForm = false}>Cancel</button>
        <button class="btn btn-primary" on:click={createContract}>Create Contract</button>
      </div>
    </div>
  {/if}

  {#if loading}
    <div class="loading">Loading...</div>
  {:else}
    <div class="contract-list">
      {#each contracts as contract}
        <div class="card contract-card">
          <div class="contract-header">
            <div>
              <h3>{contract.consumer_name} → {contract.provider_name}</h3>
              <p class="version">Consumer Version: {contract.consumer_version}</p>
            </div>
            <span class="date">{new Date(contract.created_at).toLocaleDateString()}</span>
          </div>
          <div class="interactions">
            <strong>{contract.content.interactions.length} Interactions</strong>
            {#each contract.content.interactions as interaction}
              <div class="interaction-item">
                <span class="method">{interaction.request.method}</span>
                <span class="path">{interaction.request.path}</span>
                <span class="status">{interaction.response.status}</span>
              </div>
            {/each}
          </div>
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

  .btn {
    padding: 8px 16px;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    font-size: 14px;
    font-weight: 500;
  }

  .btn-primary {
    background: #4299e1;
    color: white;
  }

  .btn-primary:hover {
    background: #3182ce;
  }

  .btn-secondary {
    background: #e2e8f0;
    color: #2d3748;
  }

  .btn-secondary:hover {
    background: #cbd5e0;
  }

  .btn-danger {
    background: #fc8181;
    color: white;
  }

  .btn-danger:hover {
    background: #f56565;
  }

  .card {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    margin-bottom: 20px;
  }

  .form-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
  }

  .form-group {
    margin-bottom: 16px;
  }

  .form-group label {
    display: block;
    margin-bottom: 6px;
    font-size: 14px;
    font-weight: 500;
    color: #4a5568;
  }

  .form-group input,
  .form-group select {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    font-size: 14px;
  }

  .form-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
  }

  .interaction-card {
    background: #f7fafc;
    padding: 16px;
    border-radius: 6px;
    margin-top: 12px;
  }

  .interaction-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    font-weight: 500;
    color: #2d3748;
  }

  .contract-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 16px;
  }

  .contract-header h3 {
    color: #2d3748;
    font-size: 18px;
  }

  .version {
    color: #718096;
    font-size: 14px;
    margin-top: 4px;
  }

  .date {
    color: #a0aec0;
    font-size: 14px;
  }

  .interactions strong {
    color: #4a5568;
    font-size: 14px;
    display: block;
    margin-bottom: 8px;
  }

  .interaction-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    background: #f7fafc;
    border-radius: 4px;
    margin-bottom: 6px;
    font-size: 14px;
  }

  .method {
    background: #4299e1;
    color: white;
    padding: 2px 8px;
    border-radius: 4px;
    font-weight: 600;
    font-size: 12px;
  }

  .path {
    color: #2d3748;
    flex: 1;
  }

  .status {
    color: #48bb78;
    font-weight: 500;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }
</style>
