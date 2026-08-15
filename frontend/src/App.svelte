<script>
  import Services from './Services.svelte'
  import Contracts from './Contracts.svelte'
  import Verification from './Verification.svelte'
  import Matrix from './Matrix.svelte'
  import Topology from './Topology.svelte'
  import Alerts from './Alerts.svelte'

  let currentPage = 'services'

  const pages = [
    { id: 'services', name: 'Services', icon: '🔧' },
    { id: 'contracts', name: 'Contracts', icon: '📄' },
    { id: 'verification', name: 'Verification', icon: '✅' },
    { id: 'matrix', name: 'Compatibility Matrix', icon: '📊' },
    { id: 'topology', name: 'Service Topology', icon: '🌐' },
    { id: 'alerts', name: 'Alerts', icon: '🔔' }
  ]
</script>

<div class="app">
  <aside class="sidebar">
    <div class="logo">
      <h1>Contract Test</h1>
    </div>
    <nav>
      {#each pages as page}
        <button 
          class="nav-item {currentPage === page.id ? 'active' : ''}"
          on:click={() => currentPage = page.id}
        >
          <span class="icon">{page.icon}</span>
          {page.name}
        </button>
      {/each}
    </nav>
  </aside>

  <main class="content">
    {#if currentPage === 'services'}
      <Services />
    {:else if currentPage === 'contracts'}
      <Contracts />
    {:else if currentPage === 'verification'}
      <Verification />
    {:else if currentPage === 'matrix'}
      <Matrix />
    {:else if currentPage === 'topology'}
      <Topology />
    {:else if currentPage === 'alerts'}
      <Alerts />
    {/if}
  </main>
</div>

<style>
  .app {
    display: flex;
    min-height: 100vh;
  }

  .sidebar {
    width: 250px;
    background: #2d3748;
    color: white;
    padding: 20px 0;
  }

  .logo {
    padding: 0 20px 20px;
    border-bottom: 1px solid #4a5568;
    margin-bottom: 20px;
  }

  .logo h1 {
    font-size: 20px;
    font-weight: 600;
  }

  .nav-item {
    width: 100%;
    padding: 12px 20px;
    background: transparent;
    border: none;
    color: #a0aec0;
    text-align: left;
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 14px;
    transition: all 0.2s;
  }

  .nav-item:hover {
    background: #4a5568;
    color: white;
  }

  .nav-item.active {
    background: #4299e1;
    color: white;
  }

  .icon {
    font-size: 18px;
  }

  .content {
    flex: 1;
    padding: 30px;
    overflow-y: auto;
  }
</style>
