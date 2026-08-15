<script>
  import { onMount } from 'svelte'

  let services = []
  let teams = []
  let loading = false
  let showForm = false
  let showTeamForm = false
  let editingService = null

  let newService = {
    name: '',
    team_id: '',
    verification_url: '',
    webhook_secret: ''
  }

  let newTeam = {
    name: '',
    description: ''
  }

  async function loadServices() {
    loading = true
    try {
      const res = await fetch('/api/services')
      if (res.ok) {
        services = await res.json()
      }
    } catch (e) {
      console.error('Failed to load services:', e)
    } finally {
      loading = false
    }
  }

  async function loadTeams() {
    try {
      const res = await fetch('/api/teams')
      if (res.ok) {
        teams = await res.json()
      }
    } catch (e) {
      console.error('Failed to load teams:', e)
    }
  }

  async function createService() {
    try {
      const res = await fetch('/api/services', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newService)
      })
      if (res.ok) {
        showForm = false
        newService = { name: '', team_id: '', verification_url: '', webhook_secret: '' }
        loadServices()
      }
    } catch (e) {
      console.error('Failed to create service:', e)
    }
  }

  async function createTeam() {
    try {
      const res = await fetch('/api/teams', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newTeam)
      })
      if (res.ok) {
        showTeamForm = false
        newTeam = { name: '', description: '' }
        loadTeams()
      }
    } catch (e) {
      console.error('Failed to create team:', e)
    }
  }

  function startEdit(service) {
    editingService = { ...service }
    showForm = true
  }

  async function updateService() {
    try {
      const res = await fetch(`/api/services/${editingService.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(editingService)
      })
      if (res.ok) {
        showForm = false
        editingService = null
        loadServices()
      }
    } catch (e) {
      console.error('Failed to update service:', e)
    }
  }

  async function deleteService(id) {
    if (!confirm('Are you sure you want to delete this service?')) return

    try {
      const res = await fetch(`/api/services/${id}`, {
        method: 'DELETE'
      })
      if (res.ok) {
        loadServices()
      }
    } catch (e) {
      console.error('Failed to delete service:', e)
    }
  }

  function cancelEdit() {
    showForm = false
    editingService = null
    newService = { name: '', team_id: '', verification_url: '', webhook_secret: '' }
  }

  onMount(() => {
    loadServices()
    loadTeams()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Services</h2>
    <div class="actions">
      <button class="btn btn-secondary" on:click={() => showTeamForm = !showTeamForm}>
        + Add Team
      </button>
      <button class="btn btn-primary" on:click={() => { showForm = !showForm; editingService = null; }}>
        + Add Service
      </button>
    </div>
  </div>

  {#if showTeamForm}
    <div class="card form-card">
      <h3>New Team</h3>
      <div class="form-group">
        <label>Name</label>
        <input type="text" bind:value={newTeam.name} />
      </div>
      <div class="form-group">
        <label>Description</label>
        <input type="text" bind:value={newTeam.description} />
      </div>
      <div class="form-actions">
        <button class="btn btn-secondary" on:click={() => showTeamForm = false}>Cancel</button>
        <button class="btn btn-primary" on:click={createTeam}>Create Team</button>
      </div>
    </div>
  {/if}

  {#if showForm}
    <div class="card form-card">
      <h3>{editingService ? 'Edit Service' : 'New Service'}</h3>
      {#if editingService}
        <div class="form-group">
          <label>ID</label>
          <input type="text" value={editingService.id} disabled />
        </div>
      {/if}
      <div class="form-group">
        <label>Service Name</label>
        {#if editingService}
          <input type="text" bind:value={editingService.name} />
        {:else}
          <input type="text" bind:value={newService.name} />
        {/if}
      </div>
      <div class="form-group">
        <label>Team</label>
        {#if editingService}
          <select bind:value={editingService.team_id}>
            <option value="">Select Team</option>
            {#each teams as team}
              <option value={team.id}>{team.name}</option>
            {/each}
          </select>
        {:else}
          <select bind:value={newService.team_id}>
            <option value="">Select Team</option>
            {#each teams as team}
              <option value={team.id}>{team.name}</option>
            {/each}
          </select>
        {/if}
      </div>
      <div class="form-group">
        <label>Verification URL</label>
        {#if editingService}
          <input type="text" bind:value={editingService.verification_url} placeholder="http://service:port" />
        {:else}
          <input type="text" bind:value={newService.verification_url} placeholder="http://service:port" />
        {/if}
      </div>
      <div class="form-group">
        <label>Webhook Secret</label>
        {#if editingService}
          <input type="text" bind:value={editingService.webhook_secret} />
        {:else}
          <input type="text" bind:value={newService.webhook_secret} />
        {/if}
      </div>
      <div class="form-actions">
        <button class="btn btn-secondary" on:click={cancelEdit}>Cancel</button>
        <button class="btn btn-primary" on:click={editingService ? updateService : createService}>
          {editingService ? 'Update Service' : 'Create Service'}
        </button>
      </div>
    </div>
  {/if}

  {#if loading}
    <div class="loading">Loading...</div>
  {:else}
    <div class="grid">
      {#each services as service}
        <div class="card service-card">
          <div class="service-header">
            <h3>{service.name}</h3>
            <div class="service-actions">
              <button class="btn-icon" on:click={() => startEdit(service)} title="Edit">
                ✏️
              </button>
              <button class="btn-icon btn-danger" on:click={() => deleteService(service.id)} title="Delete">
                🗑️
              </button>
            </div>
          </div>
          <div class="service-info">
            <p><strong>Team:</strong> {teams.find(t => t.id === service.team_id)?.name || service.team_id}</p>
            <p><strong>Verification URL:</strong> {service.verification_url || 'Not set'}</p>
            <p><strong>Latest Version:</strong> {service.latest_version || 'Unknown'}</p>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page {
    max-width: 1200px;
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

  .actions {
    display: flex;
    gap: 10px;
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

  .btn-icon {
    background: none;
    border: none;
    cursor: pointer;
    font-size: 16px;
    padding: 4px 8px;
    border-radius: 4px;
    opacity: 0.7;
  }

  .btn-icon:hover {
    opacity: 1;
    background: #e2e8f0;
  }

  .btn-icon.btn-danger:hover {
    background: #fed7d7;
  }

  .card {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
  }

  .form-card {
    margin-bottom: 24px;
  }

  .form-card h3 {
    margin-bottom: 16px;
    color: #2d3748;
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

  .form-group input:disabled {
    background: #f7fafc;
    color: #718096;
  }

  .form-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
    margin-top: 20px;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 20px;
  }

  .service-card h3 {
    color: #2d3748;
    margin-bottom: 0;
  }

  .service-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
  }

  .service-actions {
    display: flex;
    gap: 4px;
  }

  .service-info p {
    margin-bottom: 6px;
    font-size: 14px;
    color: #718096;
    word-break: break-all;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }
</style>
