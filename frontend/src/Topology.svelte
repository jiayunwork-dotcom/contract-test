<script>
  import { onMount, afterUpdate } from 'svelte'

  let topology = null
  let loading = false

  async function loadTopology() {
    loading = true
    try {
      const res = await fetch('/api/topology')
      if (res.ok) {
        topology = await res.json()
      }
    } catch (e) {
      console.error('Failed to load topology:', e)
    } finally {
      loading = false
    }
  }

  function getNodeColor(node) {
    if (node.health_status === 'healthy') return '#48bb78'
    if (node.health_status === 'unhealthy') return '#f56565'
    return '#a0aec0'
  }

  function getEdgeColor(edge) {
    if (edge.compatibility_status === 'compatible') return '#48bb78'
    if (edge.compatibility_status === 'incompatible') return '#f56565'
    return '#a0aec0'
  }

  function getNodePosition(serviceName, index, totalNodes) {
    const angle = (2 * Math.PI * index) / totalNodes
    const radius = 200
    const centerX = 300
    const centerY = 250
    return {
      x: centerX + radius * Math.cos(angle),
      y: centerY + radius * Math.sin(angle)
    }
  }

  function getNodeByName(nodes, name) {
    return nodes.find(n => n.service_name === name)
  }

  onMount(() => {
    loadTopology()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Service Topology</h2>
  </div>

  {#if loading}
    <div class="loading">Loading...</div>
  {:else if !topology || (!topology.nodes?.length && !topology.edges?.length)}
    <div class="card empty-state">
      <p>No service topology data yet.</p>
      <p>Create contracts and services to see the dependency graph.</p>
    </div>
  {:else}
    <div class="topology-container">
      <svg viewBox="0 0 600 500" class="topology-svg">
        {#each topology.edges || [] as edge, i}
          {#if getNodeByName(topology.nodes, edge.consumer_name) && getNodeByName(topology.nodes, edge.provider_name)}
            {@const consumerIndex = topology.nodes.findIndex(n => n.service_name === edge.consumer_name)}
            {@const providerIndex = topology.nodes.findIndex(n => n.service_name === edge.provider_name)}
            {@const consumerPos = getNodePosition(edge.consumer_name, consumerIndex, topology.nodes.length)}
            {@const providerPos = getNodePosition(edge.provider_name, providerIndex, topology.nodes.length)}
            <line
              x1={consumerPos.x}
              y1={consumerPos.y}
              x2={providerPos.x}
              y2={providerPos.y}
              stroke={getEdgeColor(edge)}
              stroke-width="3"
              marker-end="url(#arrowhead-{i})"
            />
            <defs>
              <marker id="arrowhead-{i}" markerWidth="10" markerHeight="7" refX="9" refY="3.5" orient="auto">
                <polygon points="0 0, 10 3.5, 0 7" fill={getEdgeColor(edge)} />
              </marker>
            </defs>
          {/if}
        {/each}

        {#each topology.nodes || [] as node, i}
          {@const pos = getNodePosition(node.service_name, i, topology.nodes.length)}
          <g>
            <circle
              cx={pos.x}
              cy={pos.y}
              r="45"
              fill={getNodeColor(node)}
              stroke="white"
              stroke-width="3"
            />
            <text
              x={pos.x}
              y={pos.y - 5}
              text-anchor="middle"
              fill="white"
              font-size="12"
              font-weight="bold"
            >
              {node.service_name}
            </text>
            <text
              x={pos.x}
              y={pos.y + 12}
              text-anchor="middle"
              fill="white"
              font-size="10"
            >
              v{node.latest_version || '?'}
            </text>
          </g>
        {/each}
      </svg>
    </div>

    <div class="legend card">
      <h3>Legend</h3>
      <div class="legend-items">
        <div class="legend-item">
          <span class="legend-dot" style="background: #48bb78"></span>
          <span>Healthy / Compatible</span>
        </div>
        <div class="legend-item">
          <span class="legend-dot" style="background: #f56565"></span>
          <span>Unhealthy / Incompatible</span>
        </div>
        <div class="legend-item">
          <span class="legend-dot" style="background: #a0aec0"></span>
          <span>Unknown / Unverified</span>
        </div>
      </div>
    </div>

    <div class="details-grid">
      <div class="card">
        <h3>Nodes ({topology.nodes?.length || 0})</h3>
        <div class="nodes-list">
          {#each topology.nodes || [] as node}
            <div class="node-item">
              <span class="node-dot" style="background: {getNodeColor(node)}"></span>
              <div>
                <strong>{node.service_name}</strong>
                <p class="node-version">v{node.latest_version || 'unknown'}</p>
              </div>
              <span class="node-badge {node.is_provider ? 'provider' : ''} {node.is_consumer ? 'consumer' : ''}">
                {#if node.is_provider && node.is_consumer}Both
                {:else if node.is_provider}Provider
                {:else if node.is_consumer}Consumer
                {:else}Unknown{/if}
              </span>
            </div>
          {/each}
        </div>
      </div>

      <div class="card">
        <h3>Edges ({topology.edges?.length || 0})</h3>
        <div class="edges-list">
          {#each topology.edges || [] as edge}
            <div class="edge-item">
              <span class="consumer">{edge.consumer_name}</span>
              <span class="arrow">→</span>
              <span class="provider">{edge.provider_name}</span>
              <span class="edge-status" style="background: {getEdgeColor(edge)}"></span>
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}
</div>

<style>
  .page {
    max-width: 1200px;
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

  .topology-container {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0,0,0,0.1);
    margin-bottom: 20px;
    text-align: center;
  }

  .topology-svg {
    max-width: 100%;
    height: auto;
  }

  .legend {
    margin-bottom: 20px;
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

  .legend-dot {
    width: 12px;
    height: 12px;
    border-radius: 50%;
  }

  .details-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
  }

  .nodes-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .node-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px;
    background: #f7fafc;
    border-radius: 6px;
  }

  .node-dot {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .node-item strong {
    color: #2d3748;
    display: block;
  }

  .node-version {
    font-size: 12px;
    color: #718096;
    margin: 0;
  }

  .node-badge {
    margin-left: auto;
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    background: #e2e8f0;
    color: #4a5568;
  }

  .node-badge.provider {
    background: #bee3f8;
    color: #2a4365;
  }

  .node-badge.consumer {
    background: #fef5e7;
    color: #7c2d12;
  }

  .edges-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .edge-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px;
    background: #f7fafc;
    border-radius: 6px;
  }

  .consumer, .provider {
    font-weight: 500;
    color: #2d3748;
  }

  .arrow {
    color: #a0aec0;
  }

  .edge-status {
    margin-left: auto;
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }
</style>
