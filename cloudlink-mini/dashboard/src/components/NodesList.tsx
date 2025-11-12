import { formatDistanceToNow } from 'date-fns'
import { Server, Cpu, HardDrive, MemoryStick, Network } from 'lucide-react'
import { Node } from '../types'

interface NodesListProps {
  nodes: Node[]
}

export default function NodesList({ nodes }: NodesListProps) {
  const getStatusColor = (status: string, lastSeen: number) => {
    const now = Date.now() / 1000
    const age = now - lastSeen
    
    if (age > 30) return 'bg-red-500'
    if (status === 'online') return 'bg-green-500'
    if (status === 'busy') return 'bg-yellow-500'
    return 'bg-gray-500'
  }

  const getStatusText = (status: string, lastSeen: number) => {
    const now = Date.now() / 1000
    const age = now - lastSeen
    
    if (age > 30) return 'Offline'
    return status.charAt(0).toUpperCase() + status.slice(1)
  }

  if (nodes.length === 0) {
    return (
      <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-8 border border-slate-700/50 text-center">
        <Server className="w-16 h-16 text-slate-600 mx-auto mb-4" />
        <h3 className="text-lg font-medium text-slate-300 mb-2">No nodes registered</h3>
        <p className="text-slate-400">Start an agent to see it appear here</p>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      {nodes.map((node) => (
        <div
          key={node.nodeId}
          className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-6 border border-slate-700/50 hover:border-slate-600/50 transition-colors"
        >
          <div className="flex items-start justify-between mb-4">
            <div className="flex items-center space-x-3">
              <div className="w-12 h-12 bg-slate-700/50 rounded-lg flex items-center justify-center">
                <Server className="w-6 h-6 text-primary-400" />
              </div>
              <div>
                <h3 className="text-lg font-semibold text-white">{node.hostname}</h3>
                <p className="text-sm text-slate-400">{node.ip}</p>
              </div>
            </div>
            
            <div className="flex items-center space-x-2">
              <div className={`w-2 h-2 rounded-full ${getStatusColor(node.status, node.lastSeen)}`} />
              <span className="text-sm text-slate-300">
                {getStatusText(node.status, node.lastSeen)}
              </span>
            </div>
          </div>

          {/* Metrics */}
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
            <div className="bg-slate-900/50 rounded-lg p-3">
              <div className="flex items-center space-x-2 mb-1">
                <Cpu className="w-4 h-4 text-blue-400" />
                <span className="text-xs text-slate-400">CPU</span>
              </div>
              <p className="text-lg font-semibold text-white">{node.cpuPct.toFixed(1)}%</p>
            </div>

            <div className="bg-slate-900/50 rounded-lg p-3">
              <div className="flex items-center space-x-2 mb-1">
                <MemoryStick className="w-4 h-4 text-green-400" />
                <span className="text-xs text-slate-400">Memory</span>
              </div>
              <p className="text-lg font-semibold text-white">
                {(node.memFreeMB / 1024).toFixed(1)} GB
              </p>
            </div>

            <div className="bg-slate-900/50 rounded-lg p-3">
              <div className="flex items-center space-x-2 mb-1">
                <HardDrive className="w-4 h-4 text-purple-400" />
                <span className="text-xs text-slate-400">Disk</span>
              </div>
              <p className="text-lg font-semibold text-white">{node.diskFreeGB} GB</p>
            </div>

            <div className="bg-slate-900/50 rounded-lg p-3">
              <div className="flex items-center space-x-2 mb-1">
                <Network className="w-4 h-4 text-orange-400" />
                <span className="text-xs text-slate-400">Mesh</span>
              </div>
              <p className="text-lg font-semibold text-white">
                {node.neighbors?.length || 0} peers
              </p>
            </div>
          </div>

          {/* Footer */}
          <div className="flex items-center justify-between text-xs text-slate-500">
            <div>
              Node ID: <span className="font-mono text-slate-400">{node.nodeId.slice(0, 8)}...</span>
            </div>
            <div>
              Last seen: {formatDistanceToNow(new Date(node.lastSeen * 1000), { addSuffix: true })}
            </div>
            {node.rttMs !== undefined && node.rttMs > 0 && (
              <div>
                Avg RTT: <span className="text-slate-400">{node.rttMs}ms</span>
              </div>
            )}
          </div>

          {/* Neighbors */}
          {node.neighbors && node.neighbors.length > 0 && (
            <div className="mt-3 pt-3 border-t border-slate-700/50">
              <p className="text-xs text-slate-400 mb-2">Connected to:</p>
              <div className="flex flex-wrap gap-2">
                {node.neighbors.map((neighborId) => {
                  const neighbor = nodes.find(n => n.nodeId === neighborId)
                  return (
                    <span
                      key={neighborId}
                      className="px-2 py-1 bg-slate-700/50 rounded text-xs text-slate-300"
                    >
                      {neighbor?.hostname || neighborId.slice(0, 8)}
                    </span>
                  )
                })}
              </div>
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
