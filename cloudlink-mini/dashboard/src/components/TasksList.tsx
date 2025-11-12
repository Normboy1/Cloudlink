import { formatDistanceToNow } from 'date-fns'
import { CheckCircle, Clock, AlertCircle, Loader, FileText, Image } from 'lucide-react'
import { Task } from '../types'

interface TasksListProps {
  tasks: Task[]
}

export default function TasksList({ tasks }: TasksListProps) {
  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'queued':
        return <Clock className="w-5 h-5 text-yellow-400" />
      case 'assigned':
      case 'running':
        return <Loader className="w-5 h-5 text-blue-400 animate-spin" />
      case 'done':
        return <CheckCircle className="w-5 h-5 text-green-400" />
      case 'error':
        return <AlertCircle className="w-5 h-5 text-red-400" />
      default:
        return <Clock className="w-5 h-5 text-gray-400" />
    }
  }

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'queued':
        return 'bg-yellow-500/10 text-yellow-400 border-yellow-500/50'
      case 'assigned':
      case 'running':
        return 'bg-blue-500/10 text-blue-400 border-blue-500/50'
      case 'done':
        return 'bg-green-500/10 text-green-400 border-green-500/50'
      case 'error':
        return 'bg-red-500/10 text-red-400 border-red-500/50'
      default:
        return 'bg-gray-500/10 text-gray-400 border-gray-500/50'
    }
  }

  const getTaskIcon = (type: string) => {
    switch (type) {
      case 'sha256':
        return <FileText className="w-5 h-5" />
      case 'resize':
        return <Image className="w-5 h-5" />
      default:
        return <FileText className="w-5 h-5" />
    }
  }

  if (tasks.length === 0) {
    return (
      <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-8 border border-slate-700/50 text-center">
        <FileText className="w-16 h-16 text-slate-600 mx-auto mb-4" />
        <h3 className="text-lg font-medium text-slate-300 mb-2">No tasks yet</h3>
        <p className="text-slate-400">Create a task to get started</p>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      {tasks.map((task) => (
        <div
          key={task.taskId}
          className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-6 border border-slate-700/50 hover:border-slate-600/50 transition-colors"
        >
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center space-x-3">
              <div className="w-12 h-12 bg-slate-700/50 rounded-lg flex items-center justify-center">
                {getTaskIcon(task.type)}
              </div>
              <div>
                <div className="flex items-center space-x-2">
                  <h3 className="text-lg font-semibold text-white capitalize">{task.type}</h3>
                  <span className={`px-2 py-1 rounded text-xs font-medium border ${getStatusColor(task.status)}`}>
                    {task.status}
                  </span>
                </div>
                <p className="text-sm text-slate-400 font-mono">{task.taskId.slice(0, 16)}...</p>
              </div>
            </div>
            
            <div className="flex items-center space-x-2">
              {getStatusIcon(task.status)}
            </div>
          </div>

          {/* Task Details */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
            <div className="bg-slate-900/50 rounded-lg p-3">
              <p className="text-xs text-slate-400 mb-1">Created</p>
              <p className="text-sm text-white">
                {formatDistanceToNow(new Date(task.createdAt * 1000), { addSuffix: true })}
              </p>
            </div>

            <div className="bg-slate-900/50 rounded-lg p-3">
              <p className="text-xs text-slate-400 mb-1">Updated</p>
              <p className="text-sm text-white">
                {formatDistanceToNow(new Date(task.updatedAt * 1000), { addSuffix: true })}
              </p>
            </div>

            <div className="bg-slate-900/50 rounded-lg p-3">
              <p className="text-xs text-slate-400 mb-1">Assigned Node</p>
              <p className="text-sm text-white font-mono">
                {task.assignedNodeId ? task.assignedNodeId.slice(0, 8) + '...' : 'None'}
              </p>
            </div>
          </div>

          {/* Error Message */}
          {task.error && (
            <div className="bg-red-500/10 border border-red-500/50 rounded-lg p-3 mb-4">
              <p className="text-sm text-red-400">
                <span className="font-semibold">Error:</span> {task.error}
              </p>
            </div>
          )}

          {/* Output */}
          {task.outputKey && task.status === 'done' && (
            <div className="bg-green-500/10 border border-green-500/50 rounded-lg p-3">
              <p className="text-xs text-green-400 mb-1">Output Available</p>
              <p className="text-sm text-white font-mono break-all">{task.outputKey}</p>
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
