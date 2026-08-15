<script>
  import { onMount } from 'svelte'

  let tasks = []
  let loading = false
  let showForm = false
  let filterProvider = ''
  let filterStatus = ''
  let expandedTaskId = null
  let taskResults = {}
  let providerNames = []

  let newTask = {
    provider_name: '',
    provider_version: '',
    callback_url: ''
  }

  async function loadTasks() {
    loading = true
    try {
      let url = '/api/verification/tasks'
      const params = new URLSearchParams()
      if (filterProvider) params.append('provider', filterProvider)
      if (filterStatus) params.append('status', filterStatus)
      if (params.toString()) url += '?' + params.toString()

      const res = await fetch(url)
      tasks = await res.json()
      
      const uniqueProviders = [...new Set(tasks.map(t => t.provider_name))]
      providerNames = uniqueProviders.sort()
    } catch (e) {
      console.error('Failed to load tasks:', e)
    }
    loading = false
  }

  async function loadTaskResults(taskId) {
    try {
      const res = await fetch(`/api/verification/tasks/${taskId}/results`)
      taskResults[taskId] = await res.json()
    } catch (e) {
      console.error('Failed to load task results:', e)
    }
  }

  async function toggleExpand(task) {
    if (expandedTaskId === task.id) {
      expandedTaskId = null
    } else {
      expandedTaskId = task.id
      if (!taskResults[task.id]) {
        await loadTaskResults(task.id)
      }
    }
  }

  async function createTask() {
    try {
      await fetch('/api/verification/tasks', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newTask)
      })
      showForm = false
      newTask = { provider_name: '', provider_version: '', callback_url: '' }
      loadTasks()
    } catch (e) {
      console.error('Failed to create task:', e)
    }
  }

  async function cancelTask(taskId, event) {
    event.stopPropagation()
    try {
      await fetch(`/api/verification/tasks/${taskId}/cancel`, { method: 'POST' })
      loadTasks()
    } catch (e) {
      console.error('Failed to cancel task:', e)
    }
  }

  function getStatusColor(status) {
    switch (status) {
      case 'completed': return 'status-success'
      case 'running': return 'status-running'
      case 'pending': return 'status-pending'
      case 'cancelled': return 'status-cancelled'
      default: return ''
    }
  }

  function getResultStatusColor(status) {
    switch (status) {
      case 'success': return 'result-success'
      case 'failed': return 'result-failed'
      case 'timeout': return 'result-timeout'
      case 'cancelled': return 'result-cancelled'
      default: return ''
    }
  }

  function getResultStatusText(status) {
    switch (status) {
      case 'success': return '成功'
      case 'failed': return '失败'
      case 'timeout': return '超时'
      case 'cancelled': return '取消'
      default: return status
    }
  }

  onMount(() => {
    loadTasks()
  })
</script>

<div class="page">
  <div class="header">
    <h2>Verification Tasks</h2>
    <button class="btn btn-primary" on:click={() => showForm = !showForm}>
      + New Verification
    </button>
  </div>

  {#if showForm}
    <div class="card form-card">
      <h3>Start Verification</h3>
      <div class="form-group">
        <label>Provider Name</label>
        <input type="text" bind:value={newTask.provider_name} />
      </div>
      <div class="form-group">
        <label>Provider Version</label>
        <input type="text" bind:value={newTask.provider_version} />
      </div>
      <div class="form-group">
        <label>Callback URL (optional)</label>
        <input type="text" bind:value={newTask.callback_url} />
      </div>
      <div class="form-actions">
        <button class="btn btn-secondary" on:click={() => showForm = false}>Cancel</button>
        <button class="btn btn-primary" on:click={createTask}>Start Verification</button>
      </div>
    </div>
  {/if}

  <div class="card filter-card">
    <h3>筛选条件</h3>
    <div class="filter-row">
      <div class="filter-group">
        <label>Provider服务名</label>
        <select bind:value={filterProvider} on:change={loadTasks}>
          <option value="">全部</option>
          {#each providerNames as name}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </div>
      <div class="filter-group">
        <label>验证状态</label>
        <select bind:value={filterStatus} on:change={loadTasks}>
          <option value="">全部</option>
          <option value="pending">pending</option>
          <option value="running">running</option>
          <option value="completed">completed</option>
          <option value="cancelled">cancelled</option>
        </select>
      </div>
      <div class="filter-group filter-actions">
        <button class="btn btn-secondary" on:click={() => { filterProvider = ''; filterStatus = ''; loadTasks(); }}>
          重置筛选
        </button>
      </div>
    </div>
  </div>

  {#if loading}
    <div class="loading">Loading...</div>
  {:else}
    <div class="task-list">
      {#if tasks.length === 0}
        <div class="card empty-card">
          <p>没有找到匹配的验证任务</p>
        </div>
      {:else}
        {#each tasks as task}
          <div class="card task-card" class:expanded={expandedTaskId === task.id} on:click={() => toggleExpand(task)}>
            <div class="task-header">
              <div>
                <h3>{task.provider_name}</h3>
                <p class="version">Version: {task.provider_version}</p>
              </div>
              <div class="header-right">
                <span class="status {getStatusColor(task.status)}">{task.status}</span>
                <span class="expand-icon">{expandedTaskId === task.id ? '▼' : '▶'}</span>
              </div>
            </div>
            <div class="task-meta">
              <span>Created: {new Date(task.created_at).toLocaleString()}</span>
              {#if task.start_time}
                <span>Started: {new Date(task.start_time).toLocaleString()}</span>
              {/if}
              {#if task.end_time}
                <span>Completed: {new Date(task.end_time).toLocaleString()}</span>
              {/if}
            </div>
            {#if task.status === 'running' || task.status === 'pending'}
              <button class="btn btn-danger btn-cancel" on:click={(e) => cancelTask(task.id, e)}>
                取消任务
              </button>
            {/if}
            
            {#if expandedTaskId === task.id}
              <div class="task-details">
                <h4>验证结果详情</h4>
                {#if taskResults[task.id] && taskResults[task.id].length > 0}
                  <div class="results-list">
                    {#each taskResults[task.id] as result}
                      <div class="result-item">
                        <div class="result-header">
                          <div class="result-info">
                            <span class="consumer-info">
                              <strong>{result.consumer_name}</strong> @ {result.consumer_version}
                            </span>
                            <span class="interaction-desc">{result.interaction_description || result.interaction_id}</span>
                          </div>
                          <span class="result-status {getResultStatusColor(result.status)}">
                            {getResultStatusText(result.status)}
                          </span>
                        </div>
                        {#if result.status === 'failed'}
                          <div class="result-error">
                            <p><strong>失败原因:</strong> {result.error || '未知错误'}</p>
                            {#if result.actual_response}
                              <p><strong>实际响应状态码:</strong> {result.actual_response.status}</p>
                            {/if}
                          </div>
                        {/if}
                        <div class="result-duration">
                          耗时: {result.duration_ms}ms
                        </div>
                      </div>
                    {/each}
                  </div>
                {:else}
                  <p class="no-results">暂无验证结果</p>
                {/if}
              </div>
            {/if}
          </div>
        {/each}
      {/if}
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

  .form-group input {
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

  .filter-card {
    margin-bottom: 20px;
  }

  .filter-card h3 {
    font-size: 16px;
    color: #2d3748;
    margin-bottom: 16px;
  }

  .filter-row {
    display: flex;
    gap: 16px;
    align-items: flex-end;
    flex-wrap: wrap;
  }

  .filter-group {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .filter-group label {
    font-size: 13px;
    font-weight: 500;
    color: #4a5568;
  }

  .filter-group select {
    padding: 10px 12px;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    font-size: 14px;
    min-width: 180px;
    background: white;
  }

  .filter-actions {
    margin-left: auto;
  }

  .task-card {
    cursor: pointer;
    transition: box-shadow 0.2s, transform 0.2s;
  }

  .task-card:hover {
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
    transform: translateY(-1px);
  }

  .task-card.expanded {
    cursor: default;
  }

  .task-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 12px;
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .expand-icon {
    font-size: 12px;
    color: #718096;
    transition: transform 0.2s;
  }

  .task-header h3 {
    color: #2d3748;
    font-size: 18px;
  }

  .version {
    color: #718096;
    font-size: 14px;
    margin-top: 4px;
  }

  .status {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
  }

  .status-success {
    background: #c6f6d5;
    color: #22543d;
  }

  .status-running {
    background: #bee3f8;
    color: #2a4365;
  }

  .status-pending {
    background: #feebc8;
    color: #744210;
  }

  .status-cancelled {
    background: #fed7d7;
    color: #742a2a;
  }

  .task-meta {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: 13px;
    color: #a0aec0;
  }

  .btn-cancel {
    margin-top: 12px;
    width: auto;
  }

  .loading {
    text-align: center;
    padding: 40px;
    color: #718096;
  }

  .empty-card {
    text-align: center;
    color: #718096;
  }

  .task-details {
    margin-top: 20px;
    padding-top: 20px;
    border-top: 1px solid #e2e8f0;
  }

  .task-details h4 {
    font-size: 16px;
    color: #2d3748;
    margin-bottom: 16px;
  }

  .results-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .result-item {
    padding: 16px;
    background: #f7fafc;
    border-radius: 6px;
    border: 1px solid #e2e8f0;
  }

  .result-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 12px;
  }

  .result-info {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .consumer-info {
    font-size: 14px;
    font-weight: 500;
    color: #2d3748;
  }

  .interaction-desc {
    font-size: 13px;
    color: #718096;
  }

  .result-status {
    padding: 4px 10px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 600;
  }

  .result-success {
    background: #c6f6d5;
    color: #22543d;
  }

  .result-failed {
    background: #fed7d7;
    color: #742a2a;
  }

  .result-timeout {
    background: #feebc8;
    color: #744210;
  }

  .result-cancelled {
    background: #e2e8f0;
    color: #4a5568;
  }

  .result-error {
    margin-bottom: 8px;
    padding: 12px;
    background: #fff5f5;
    border-radius: 4px;
    border-left: 4px solid #fc8181;
  }

  .result-error p {
    margin: 4px 0;
    font-size: 13px;
    color: #742a2a;
  }

  .result-duration {
    font-size: 12px;
    color: #a0aec0;
  }

  .no-results {
    text-align: center;
    color: #718096;
    padding: 20px;
  }
</style>
