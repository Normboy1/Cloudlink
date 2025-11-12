export interface Node {
  nodeId: string
  hostname: string
  ip: string
  cpuPct: number
  memFreeMB: number
  diskFreeGB: number
  upSince: number
  lastSeen: number
  status: 'online' | 'busy' | 'offline'
  neighbors?: string[]
  rttMs?: number
  publicKey?: string
}

export interface Task {
  taskId: string
  type: 'sha256' | 'resize'
  status: 'queued' | 'assigned' | 'running' | 'done' | 'error'
  assignedNodeId?: string
  inputKey?: string
  inputUrl?: string
  outputKey?: string
  createdAt: number
  updatedAt: number
  error?: string
}

export interface GraphNode {
  id: string
  name: string
  status: string
  val: number
}

export interface GraphLink {
  source: string
  target: string
  value: number
}
