import { useState, useEffect } from 'react'
import { Activity, Network, ListTodo, Settings } from 'lucide-react'
import NodesList from './components/NodesList'
import TasksList from './components/TasksList'
import MeshTopology from './components/MeshTopology'
import CreateTaskModal from './components/CreateTaskModal'
import { Node, Task } from './types'

// Get API URL from environment or use default
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:3001'

function App() {
  const [activeTab, setActiveTab] = useState<'nodes' | 'tasks' | 'mesh'>('nodes')
  const [nodes, setNodes] = useState<Node[]>([])
  const [tasks, setTasks] = useState<Task[]>([])
  const [showCreateTask, setShowCreateTask] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // Fetch nodes
  const fetchNodes = async () => {
    try {
      const response = await fetch(`${API_URL}/nodes`)
      if (!response.ok) throw new Error('Failed to fetch nodes')
      const data = await response.json()
      setNodes(data.nodes || [])
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch nodes')
      console.error('Error fetching nodes:', err)
    }
  }

  // Fetch tasks
  const fetchTasks = async () => {
    try {
      const response = await fetch(`${API_URL}/tasks`)
      if (!response.ok) throw new Error('Failed to fetch tasks')
      const data = await response.json()
      setTasks(data.tasks || [])
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch tasks')
      console.error('Error fetching tasks:', err)
    }
  }

  // Initial load
  useEffect(() => {
    const loadData = async () => {
      setLoading(true)
      await Promise.all([fetchNodes(), fetchTasks()])
      setLoading(false)
    }
    loadData()
  }, [])

  // Auto-refresh every 5 seconds
  useEffect(() => {
    const interval = setInterval(() => {
      fetchNodes()
      fetchTasks()
    }, 5000)
    return () => clearInterval(interval)
  }, [])

  const stats = {
    totalNodes: nodes.length,
    onlineNodes: nodes.filter(n => n.status === 'online').length,
    totalTasks: tasks.length,
    queuedTasks: tasks.filter(t => t.status === 'queued').length,
    runningTasks: tasks.filter(t => t.status === 'assigned' || t.status === 'running').length,
    completedTasks: tasks.filter(t => t.status === 'done').length,
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900">
      {/* Header */}
      <header className="bg-slate-900/50 backdrop-blur-sm border-b border-slate-700/50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-3">
              <div className="w-10 h-10 bg-gradient-to-br from-primary-500 to-primary-600 rounded-lg flex items-center justify-center">
                <Network className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-2xl font-bold text-white">CloudLink Mini</h1>
                <p className="text-sm text-slate-400">AWS-Powered Mesh Network</p>
              </div>
            </div>
            
            <button
              onClick={() => setShowCreateTask(true)}
              className="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg font-medium transition-colors"
            >
              Create Task
            </button>
          </div>
        </div>
      </header>

      {/* Stats Bar */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
          <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-4 border border-slate-700/50">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">Total Nodes</p>
                <p className="text-2xl font-bold text-white">{stats.totalNodes}</p>
              </div>
              <div className="w-12 h-12 bg-primary-500/10 rounded-lg flex items-center justify-center">
                <Activity className="w-6 h-6 text-primary-400" />
              </div>
            </div>
            <p className="text-xs text-slate-500 mt-2">
              {stats.onlineNodes} online
            </p>
          </div>

          <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-4 border border-slate-700/50">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">Queued</p>
                <p className="text-2xl font-bold text-white">{stats.queuedTasks}</p>
              </div>
              <div className="w-12 h-12 bg-yellow-500/10 rounded-lg flex items-center justify-center">
                <ListTodo className="w-6 h-6 text-yellow-400" />
              </div>
            </div>
            <p className="text-xs text-slate-500 mt-2">
              Waiting for nodes
            </p>
          </div>

          <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-4 border border-slate-700/50">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">Running</p>
                <p className="text-2xl font-bold text-white">{stats.runningTasks}</p>
              </div>
              <div className="w-12 h-12 bg-blue-500/10 rounded-lg flex items-center justify-center">
                <Settings className="w-6 h-6 text-blue-400 animate-spin" />
              </div>
            </div>
            <p className="text-xs text-slate-500 mt-2">
              In progress
            </p>
          </div>

          <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-4 border border-slate-700/50">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-400">Completed</p>
                <p className="text-2xl font-bold text-white">{stats.completedTasks}</p>
              </div>
              <div className="w-12 h-12 bg-green-500/10 rounded-lg flex items-center justify-center">
                <Activity className="w-6 h-6 text-green-400" />
              </div>
            </div>
            <p className="text-xs text-slate-500 mt-2">
              Total finished
            </p>
          </div>
        </div>
      </div>

      {/* Tabs */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="border-b border-slate-700/50">
          <nav className="flex space-x-8">
            <button
              onClick={() => setActiveTab('nodes')}
              className={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${
                activeTab === 'nodes'
                  ? 'border-primary-500 text-primary-400'
                  : 'border-transparent text-slate-400 hover:text-slate-300 hover:border-slate-300'
              }`}
            >
              Nodes
            </button>
            <button
              onClick={() => setActiveTab('tasks')}
              className={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${
                activeTab === 'tasks'
                  ? 'border-primary-500 text-primary-400'
                  : 'border-transparent text-slate-400 hover:text-slate-300 hover:border-slate-300'
              }`}
            >
              Tasks
            </button>
            <button
              onClick={() => setActiveTab('mesh')}
              className={`py-4 px-1 border-b-2 font-medium text-sm transition-colors ${
                activeTab === 'mesh'
                  ? 'border-primary-500 text-primary-400'
                  : 'border-transparent text-slate-400 hover:text-slate-300 hover:border-slate-300'
              }`}
            >
              Mesh Topology
            </button>
          </nav>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        {loading ? (
          <div className="flex items-center justify-center h-64">
            <div className="text-center">
              <Settings className="w-12 h-12 text-primary-400 animate-spin mx-auto mb-4" />
              <p className="text-slate-400">Loading...</p>
            </div>
          </div>
        ) : error ? (
          <div className="bg-red-500/10 border border-red-500/50 rounded-lg p-4">
            <p className="text-red-400">Error: {error}</p>
            <p className="text-sm text-slate-400 mt-2">
              Make sure the API is running at: {API_URL}
            </p>
          </div>
        ) : (
          <>
            {activeTab === 'nodes' && <NodesList nodes={nodes} />}
            {activeTab === 'tasks' && <TasksList tasks={tasks} />}
            {activeTab === 'mesh' && <MeshTopology nodes={nodes} />}
          </>
        )}
      </div>

      {/* Create Task Modal */}
      {showCreateTask && (
        <CreateTaskModal
          apiUrl={API_URL}
          onClose={() => setShowCreateTask(false)}
          onTaskCreated={() => {
            fetchTasks()
            setShowCreateTask(false)
          }}
        />
      )}
    </div>
  )
}

export default App
