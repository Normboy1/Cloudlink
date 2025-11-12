"""
WebRTC-based mesh networking
"""

import asyncio
import json
import logging
import time
from typing import Dict, List, Optional

logger = logging.getLogger(__name__)

try:
    from aiortc import RTCPeerConnection, RTCDataChannel, RTCConfiguration, RTCIceServer
    WEBRTC_AVAILABLE = True
except ImportError:
    logger.warning("aiortc not installed. Mesh networking disabled. Run: pip install aiortc")
    WEBRTC_AVAILABLE = False


class PeerConnection:
    """Represents a connection to a peer node"""
    
    def __init__(self, peer_id: str, pc: 'RTCPeerConnection', dc: Optional['RTCDataChannel'] = None):
        self.peer_id = peer_id
        self.pc = pc
        self.dc = dc
        self.rtt_ms: Optional[int] = None
        self.last_ping: Optional[float] = None
        self.ping_timestamps: Dict[str, float] = {}
        self.connected = False
    
    def update_rtt(self, rtt_ms: int):
        """Update RTT measurement"""
        self.rtt_ms = rtt_ms
        logger.debug(f"Peer {self.peer_id} RTT: {rtt_ms}ms")


class MeshNetwork:
    """Manages P2P mesh connections via WebRTC"""
    
    def __init__(self, node_id: str, api_url: str, headers: dict, max_neighbors: int = 3):
        self.node_id = node_id
        self.api_url = api_url
        self.headers = headers
        self.max_neighbors = max_neighbors
        self.peers: Dict[str, PeerConnection] = {}
        self.running = False
        
        if not WEBRTC_AVAILABLE:
            logger.error("WebRTC not available - mesh networking disabled")
    
    async def start(self):
        """Start mesh network"""
        if not WEBRTC_AVAILABLE:
            return
        
        self.running = True
        logger.info("Mesh network started")
        
        # Start background tasks
        asyncio.create_task(self._accept_offers_loop())
        asyncio.create_task(self._ping_loop())
    
    async def stop(self):
        """Stop mesh network and close all connections"""
        self.running = False
        
        for peer in list(self.peers.values()):
            await peer.pc.close()
        
        self.peers.clear()
        logger.info("Mesh network stopped")
    
    async def maintain_connections(self):
        """Maintain optimal peer connections"""
        if not WEBRTC_AVAILABLE:
            return
        
        try:
            # Get list of available peers
            peers = await self._get_available_peers()
            
            if not peers:
                logger.debug("No peers available")
                return
            
            # Remove dead connections
            await self._cleanup_dead_peers()
            
            # Connect to new peers if below max
            current_count = len(self.peers)
            if current_count < self.max_neighbors:
                needed = self.max_neighbors - current_count
                candidates = [p for p in peers if p['nodeId'] not in self.peers][:needed]
                
                for peer in candidates:
                    logger.info(f"Connecting to peer {peer['nodeId']}")
                    await self._connect_to_peer(peer['nodeId'])
            
            # Optimize connections (replace high-RTT peers with better ones)
            await self._optimize_connections(peers)
            
        except Exception as e:
            logger.error(f"Error maintaining connections: {e}")
    
    async def _get_available_peers(self) -> List[dict]:
        """Fetch available peers from API"""
        import requests
        
        try:
            response = requests.get(
                f"{self.api_url}/peers",
                headers=self.headers,
                params={"nodeId": self.node_id},
                timeout=10
            )
            response.raise_for_status()
            
            data = response.json()
            return data.get("peers", [])
            
        except Exception as e:
            logger.error(f"Error fetching peers: {e}")
            return []
    
    async def _connect_to_peer(self, peer_id: str):
        """Initiate WebRTC connection to a peer"""
        if not WEBRTC_AVAILABLE:
            return
        
        try:
            # Create peer connection
            config = RTCConfiguration(
                iceServers=[
                    RTCIceServer(urls=["stun:stun.l.google.com:19302"]),
                    RTCIceServer(urls=["stun:stun1.l.google.com:19302"])
                ]
            )
            pc = RTCPeerConnection(configuration=config)
            
            # Create data channel
            dc = pc.createDataChannel("mesh")
            
            # Set up data channel handlers
            peer_conn = PeerConnection(peer_id, pc, dc)
            self.peers[peer_id] = peer_conn
            
            @dc.on("open")
            def on_open():
                logger.info(f"Data channel opened to {peer_id}")
                peer_conn.connected = True
            
            @dc.on("close")
            def on_close():
                logger.info(f"Data channel closed to {peer_id}")
                peer_conn.connected = False
            
            @dc.on("message")
            def on_message(message):
                self._handle_message(peer_id, message)
            
            # Create offer
            offer = await pc.createOffer()
            await pc.setLocalDescription(offer)
            
            # Send offer via signaling server
            await self._send_signal("offer", peer_id, pc.localDescription.sdp)
            
            # Wait for answer
            answer = await self._wait_for_answer(peer_id, timeout=10)
            
            if answer:
                from aiortc import RTCSessionDescription
                await pc.setRemoteDescription(
                    RTCSessionDescription(sdp=answer['sdp'], type='answer')
                )
                logger.info(f"Connected to peer {peer_id}")
            else:
                logger.warning(f"No answer received from {peer_id}")
                await pc.close()
                del self.peers[peer_id]
                
        except Exception as e:
            logger.error(f"Error connecting to peer {peer_id}: {e}")
            if peer_id in self.peers:
                del self.peers[peer_id]
    
    async def _accept_offers_loop(self):
        """Accept incoming connection offers"""
        if not WEBRTC_AVAILABLE:
            return
        
        while self.running:
            try:
                await self._process_incoming_offers()
                await asyncio.sleep(2)
            except Exception as e:
                logger.error(f"Error in accept loop: {e}")
                await asyncio.sleep(5)
    
    async def _process_incoming_offers(self):
        """Process pending offers from signaling server"""
        import requests
        
        try:
            response = requests.get(
                f"{self.api_url}/signal/inbox",
                headers=self.headers,
                params={"nodeId": self.node_id},
                timeout=10
            )
            response.raise_for_status()
            
            signals = response.json()
            
            for signal in signals:
                if signal.get('kind') == 'offer':
                    await self._accept_offer(signal)
                    
        except Exception as e:
            logger.error(f"Error processing offers: {e}")
    
    async def _accept_offer(self, signal: dict):
        """Accept an incoming connection offer"""
        if not WEBRTC_AVAILABLE:
            return
        
        peer_id = signal['fromNodeId']
        
        # Skip if already connected or at max capacity
        if peer_id in self.peers or len(self.peers) >= self.max_neighbors:
            return
        
        try:
            from aiortc import RTCSessionDescription
            
            # Create peer connection
            config = RTCConfiguration(
                iceServers=[
                    RTCIceServer(urls=["stun:stun.l.google.com:19302"])
                ]
            )
            pc = RTCPeerConnection(configuration=config)
            peer_conn = PeerConnection(peer_id, pc)
            self.peers[peer_id] = peer_conn
            
            # Handle data channel
            @pc.on("datachannel")
            def on_datachannel(channel: RTCDataChannel):
                peer_conn.dc = channel
                
                @channel.on("open")
                def on_open():
                    logger.info(f"Data channel opened from {peer_id}")
                    peer_conn.connected = True
                
                @channel.on("message")
                def on_message(message):
                    self._handle_message(peer_id, message)
            
            # Set remote description
            await pc.setRemoteDescription(
                RTCSessionDescription(sdp=signal['sdp'], type='offer')
            )
            
            # Create answer
            answer = await pc.createAnswer()
            await pc.setLocalDescription(answer)
            
            # Send answer via signaling server
            await self._send_signal("answer", peer_id, pc.localDescription.sdp)
            
            logger.info(f"Accepted connection from {peer_id}")
            
        except Exception as e:
            logger.error(f"Error accepting offer from {peer_id}: {e}")
            if peer_id in self.peers:
                del self.peers[peer_id]
    
    async def _send_signal(self, kind: str, to_node: str, sdp: str):
        """Send signaling message via API"""
        import requests
        
        endpoint = f"{self.api_url}/signal/{kind}"
        payload = {
            "fromNodeId": self.node_id,
            "toNodeId": to_node,
            "sdp": sdp
        }
        
        response = requests.post(
            endpoint,
            headers=self.headers,
            json=payload,
            timeout=10
        )
        response.raise_for_status()
    
    async def _wait_for_answer(self, peer_id: str, timeout: int = 10) -> Optional[dict]:
        """Wait for answer from signaling server"""
        import requests
        
        start = time.time()
        while time.time() - start < timeout:
            try:
                response = requests.get(
                    f"{self.api_url}/signal/inbox",
                    headers=self.headers,
                    params={"nodeId": self.node_id},
                    timeout=5
                )
                response.raise_for_status()
                
                signals = response.json()
                
                for signal in signals:
                    if (signal.get('kind') == 'answer' and 
                        signal.get('fromNodeId') == peer_id):
                        return signal
                
                await asyncio.sleep(1)
                
            except Exception as e:
                logger.error(f"Error waiting for answer: {e}")
                await asyncio.sleep(1)
        
        return None
    
    def _handle_message(self, peer_id: str, message: str):
        """Handle incoming message from peer"""
        try:
            msg = json.loads(message)
            msg_type = msg.get("type")
            
            if msg_type == "ping":
                # Respond with pong
                peer = self.peers.get(peer_id)
                if peer and peer.dc:
                    pong = json.dumps({"type": "pong", "t": msg["t"]})
                    peer.dc.send(pong)
            
            elif msg_type == "pong":
                # Calculate RTT
                peer = self.peers.get(peer_id)
                if peer:
                    t_str = str(msg["t"])
                    if t_str in peer.ping_timestamps:
                        rtt = int((time.time() - peer.ping_timestamps[t_str]) * 1000)
                        peer.update_rtt(rtt)
                        del peer.ping_timestamps[t_str]
            
        except Exception as e:
            logger.error(f"Error handling message from {peer_id}: {e}")
    
    async def _ping_loop(self):
        """Send periodic pings to measure RTT"""
        while self.running:
            try:
                for peer_id, peer in list(self.peers.items()):
                    if peer.connected and peer.dc:
                        t = time.time()
                        peer.ping_timestamps[str(t)] = t
                        ping = json.dumps({"type": "ping", "t": t})
                        peer.dc.send(ping)
                
                await asyncio.sleep(3)
                
            except Exception as e:
                logger.error(f"Error in ping loop: {e}")
                await asyncio.sleep(5)
    
    async def _cleanup_dead_peers(self):
        """Remove disconnected peers"""
        for peer_id in list(self.peers.keys()):
            peer = self.peers[peer_id]
            if not peer.connected:
                logger.info(f"Removing dead peer {peer_id}")
                await peer.pc.close()
                del self.peers[peer_id]
    
    async def _optimize_connections(self, available_peers: List[dict]):
        """Replace high-RTT peers with better candidates"""
        if len(self.peers) < self.max_neighbors:
            return
        
        # Find worst peer (highest RTT)
        worst_peer = None
        worst_rtt = 0
        
        for peer in self.peers.values():
            if peer.rtt_ms and peer.rtt_ms > worst_rtt:
                worst_rtt = peer.rtt_ms
                worst_peer = peer
        
        # Only optimize if worst RTT is above threshold (e.g., 200ms)
        if worst_peer and worst_rtt > 200:
            # Find better candidate
            candidates = [p for p in available_peers if p['nodeId'] not in self.peers]
            if candidates:
                # Disconnect worst peer
                logger.info(f"Replacing peer {worst_peer.peer_id} (RTT: {worst_rtt}ms)")
                await worst_peer.pc.close()
                del self.peers[worst_peer.peer_id]
                
                # Connect to new peer
                await self._connect_to_peer(candidates[0]['nodeId'])
    
    def get_neighbor_ids(self) -> List[str]:
        """Get list of connected neighbor IDs"""
        return [peer_id for peer_id, peer in self.peers.items() if peer.connected]
    
    def get_average_rtt(self) -> int:
        """Get average RTT across all peers"""
        rtts = [peer.rtt_ms for peer in self.peers.values() if peer.rtt_ms]
        return int(sum(rtts) / len(rtts)) if rtts else 0
