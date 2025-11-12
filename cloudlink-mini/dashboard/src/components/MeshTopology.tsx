import { useEffect, useRef, useMemo } from 'react'
import { Network } from 'lucide-react'
import { Node } from '../types'

interface MeshTopologyProps {
  nodes: Node[]
}

export default function MeshTopology({ nodes }: MeshTopologyProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null)

  // Build graph data
  const graphData = useMemo(() => {
    const nodeMap = new Map(nodes.map(n => [n.nodeId, n]))
    
    const graphNodes = nodes.map(node => ({
      id: node.nodeId,
      label: node.hostname,
      status: node.status,
      x: Math.random() * 800,
      y: Math.random() * 600,
      vx: 0,
      vy: 0
    }))

    const links: Array<{ source: string; target: string }> = []
    const seen = new Set<string>()

    nodes.forEach(node => {
      if (node.neighbors) {
        node.neighbors.forEach(neighborId => {
          if (nodeMap.has(neighborId)) {
            const key = [node.nodeId, neighborId].sort().join('-')
            if (!seen.has(key)) {
              links.push({ source: node.nodeId, target: neighborId })
              seen.add(key)
            }
          }
        })
      }
    })

    return { nodes: graphNodes, links }
  }, [nodes])

  // Simple force-directed layout
  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) return

    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const width = canvas.width
    const height = canvas.height

    let animationId: number

    const simulate = () => {
      // Clear canvas
      ctx.fillStyle = '#0f172a'
      ctx.fillRect(0, 0, width, height)

      // Apply forces
      const nodes = graphData.nodes
      const links = graphData.links

      // Repulsion between nodes
      for (let i = 0; i < nodes.length; i++) {
        for (let j = i + 1; j < nodes.length; j++) {
          const dx = nodes[j].x - nodes[i].x
          const dy = nodes[j].y - nodes[i].y
          const dist = Math.sqrt(dx * dx + dy * dy) || 1
          const force = 5000 / (dist * dist)
          
          nodes[i].vx -= (dx / dist) * force
          nodes[i].vy -= (dy / dist) * force
          nodes[j].vx += (dx / dist) * force
          nodes[j].vy += (dy / dist) * force
        }
      }

      // Attraction along links
      links.forEach(link => {
        const source = nodes.find(n => n.id === link.source)
        const target = nodes.find(n => n.id === link.target)
        
        if (source && target) {
          const dx = target.x - source.x
          const dy = target.y - source.y
          const dist = Math.sqrt(dx * dx + dy * dy) || 1
          const force = dist * 0.01
          
          source.vx += (dx / dist) * force
          source.vy += (dy / dist) * force
          target.vx -= (dx / dist) * force
          target.vy -= (dy / dist) * force
        }
      })

      // Center attraction
      nodes.forEach(node => {
        const dx = width / 2 - node.x
        const dy = height / 2 - node.y
        node.vx += dx * 0.001
        node.vy += dy * 0.001
      })

      // Update positions
      nodes.forEach(node => {
        node.vx *= 0.9 // Damping
        node.vy *= 0.9
        node.x += node.vx
        node.y += node.vy

        // Boundary
        node.x = Math.max(50, Math.min(width - 50, node.x))
        node.y = Math.max(50, Math.min(height - 50, node.y))
      })

      // Draw links
      ctx.strokeStyle = '#334155'
      ctx.lineWidth = 2
      links.forEach(link => {
        const source = nodes.find(n => n.id === link.source)
        const target = nodes.find(n => n.id === link.target)
        
        if (source && target) {
          ctx.beginPath()
          ctx.moveTo(source.x, source.y)
          ctx.lineTo(target.x, target.y)
          ctx.stroke()
        }
      })

      // Draw nodes
      nodes.forEach(node => {
        const radius = 20
        
        // Node circle
        ctx.fillStyle = node.status === 'online' ? '#10b981' : '#6b7280'
        ctx.beginPath()
        ctx.arc(node.x, node.y, radius, 0, Math.PI * 2)
        ctx.fill()
        
        // Border
        ctx.strokeStyle = '#1e293b'
        ctx.lineWidth = 3
        ctx.stroke()
        
        // Label
        ctx.fillStyle = '#ffffff'
        ctx.font = '12px sans-serif'
        ctx.textAlign = 'center'
        ctx.fillText(node.label, node.x, node.y + radius + 15)
      })

      animationId = requestAnimationFrame(simulate)
    }

    simulate()

    return () => {
      if (animationId) {
        cancelAnimationFrame(animationId)
      }
    }
  }, [graphData])

  if (nodes.length === 0) {
    return (
      <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-8 border border-slate-700/50 text-center">
        <Network className="w-16 h-16 text-slate-600 mx-auto mb-4" />
        <h3 className="text-lg font-medium text-slate-300 mb-2">No mesh network</h3>
        <p className="text-slate-400">Start multiple agents to see mesh connections</p>
      </div>
    )
  }

  return (
    <div className="bg-slate-800/50 backdrop-blur-sm rounded-lg p-6 border border-slate-700/50">
      <div className="mb-4">
        <h3 className="text-lg font-semibold text-white mb-2">Mesh Network Topology</h3>
        <p className="text-sm text-slate-400">
          {graphData.nodes.length} nodes, {graphData.links.length} connections
        </p>
      </div>
      
      <div className="bg-slate-900/50 rounded-lg overflow-hidden">
        <canvas
          ref={canvasRef}
          width={800}
          height={600}
          className="w-full"
          style={{ maxHeight: '600px' }}
        />
      </div>

      <div className="mt-4 flex items-center justify-center space-x-6 text-sm">
        <div className="flex items-center space-x-2">
          <div className="w-4 h-4 bg-green-500 rounded-full" />
          <span className="text-slate-400">Online</span>
        </div>
        <div className="flex items-center space-x-2">
          <div className="w-4 h-4 bg-gray-500 rounded-full" />
          <span className="text-slate-400">Offline</span>
        </div>
        <div className="flex items-center space-x-2">
          <div className="w-8 h-0.5 bg-slate-600" />
          <span className="text-slate-400">P2P Connection</span>
        </div>
      </div>
    </div>
  )
}
