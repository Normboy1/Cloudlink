#!/usr/bin/env python3
"""
CloudLink Mini Agent
Cross-platform node agent with mesh networking capabilities
"""

import os
import time
import json
import asyncio
import logging
from pathlib import Path
from typing import Optional

from metrics import get_system_metrics
from tasks import TaskRunner
from mesh import MeshNetwork

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

# Configuration from environment
API_URL = os.getenv("API_URL")
API_KEY = os.getenv("API_KEY", "")
HEARTBEAT_INTERVAL = int(os.getenv("HEARTBEAT_INTERVAL", "10"))
TASK_POLL_INTERVAL = int(os.getenv("TASK_POLL_INTERVAL", "5"))
MESH_ENABLED = os.getenv("MESH_ENABLED", "true").lower() == "true"
MAX_NEIGHBORS = int(os.getenv("MAX_NEIGHBORS", "3"))

# Storage
NODE_ID_FILE = Path(".cloudlink-nodeid")
WORK_DIR = Path("work")


class CloudLinkAgent:
    """Main agent class"""
    
    def __init__(self):
        self.node_id: Optional[str] = None
        self.api_url = API_URL
        self.headers = {"x-api-key": API_KEY} if API_KEY else {}
        self.task_runner = TaskRunner(self.api_url, self.headers)
        self.mesh: Optional[MeshNetwork] = None
        self.running = False
        
        # Ensure work directory exists
        WORK_DIR.mkdir(exist_ok=True)
        
        if not self.api_url:
            raise ValueError("API_URL environment variable is required")
    
    async def register(self):
        """Register this node with the control plane"""
        import socket
        import requests
        
        # Check if we already have a node ID
        if NODE_ID_FILE.exists():
            self.node_id = NODE_ID_FILE.read_text().strip()
            logger.info(f"Using existing node ID: {self.node_id}")
            return
        
        # Register new node
        try:
            hostname = socket.gethostname()
            # Get actual network IP (not localhost)
            s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
            s.connect(("8.8.8.8", 80))
            ip = s.getsockname()[0]
            s.close()
        except Exception as e:
            logger.warning(f"Could not get hostname/IP: {e}")
            hostname = "unknown"
            ip = "0.0.0.0"
        
        metrics = get_system_metrics()
        
        payload = {
            "hostname": hostname,
            "ip": ip,
            "cpuPct": metrics["cpuPct"],
            "memFreeMB": metrics["memFreeMB"],
            "diskFreeGB": metrics["diskFreeGB"]
        }
        
        logger.info("Registering node...")
        response = requests.post(
            f"{self.api_url}/register",
            headers=self.headers,
            json=payload,
            timeout=10
        )
        response.raise_for_status()
        
        data = response.json()
        self.node_id = data["nodeId"]
        NODE_ID_FILE.write_text(self.node_id)
        
        logger.info(f"Registered as node: {self.node_id}")
    
    async def send_heartbeat(self):
        """Send heartbeat with current metrics"""
        import requests
        
        metrics = get_system_metrics()
        
        payload = {
            "nodeId": self.node_id,
            "cpuPct": metrics["cpuPct"],
            "memFreeMB": metrics["memFreeMB"],
            "diskFreeGB": metrics["diskFreeGB"],
            "status": "online"
        }
        
        # Add mesh info if available
        if self.mesh and MESH_ENABLED:
            neighbors = self.mesh.get_neighbor_ids()
            avg_rtt = self.mesh.get_average_rtt()
            if neighbors:
                payload["neighbors"] = neighbors
                payload["rttMs"] = avg_rtt
        
        try:
            response = requests.post(
                f"{self.api_url}/heartbeat",
                headers=self.headers,
                json=payload,
                timeout=10
            )
            response.raise_for_status()
            logger.debug("Heartbeat sent")
        except Exception as e:
            logger.error(f"Heartbeat failed: {e}")
    
    async def request_and_execute_task(self):
        """Request a task and execute it"""
        import requests
        
        try:
            # Request task
            response = requests.post(
                f"{self.api_url}/requestTask",
                headers=self.headers,
                json={"nodeId": self.node_id},
                timeout=10
            )
            response.raise_for_status()
            
            data = response.json()
            task = data.get("task")
            
            if not task:
                logger.debug("No tasks available")
                return
            
            logger.info(f"Received task: {task['taskId']} ({task['type']})")
            
            # Execute task
            status, output_key, error = await self.task_runner.run_task(task)
            
            # Report completion
            completion_payload = {
                "taskId": task["taskId"],
                "status": status,
                "outputKey": output_key,
                "error": error
            }
            
            response = requests.post(
                f"{self.api_url}/completeTask",
                headers=self.headers,
                json=completion_payload,
                timeout=10
            )
            response.raise_for_status()
            
            logger.info(f"Task {task['taskId']} completed with status: {status}")
            
        except Exception as e:
            logger.error(f"Task execution failed: {e}")
    
    async def heartbeat_loop(self):
        """Continuous heartbeat loop"""
        while self.running:
            await self.send_heartbeat()
            await asyncio.sleep(HEARTBEAT_INTERVAL)
    
    async def task_loop(self):
        """Continuous task polling loop"""
        while self.running:
            await self.request_and_execute_task()
            await asyncio.sleep(TASK_POLL_INTERVAL)
    
    async def mesh_loop(self):
        """Mesh network maintenance loop"""
        if not MESH_ENABLED or not self.mesh:
            return
        
        while self.running:
            try:
                # Refresh peer connections
                await self.mesh.maintain_connections()
                await asyncio.sleep(30)  # Check every 30 seconds
            except Exception as e:
                logger.error(f"Mesh maintenance error: {e}")
                await asyncio.sleep(5)
    
    async def run(self):
        """Main agent loop"""
        self.running = True
        
        # Register node
        await self.register()
        
        # Initialize mesh network
        if MESH_ENABLED:
            logger.info("Initializing mesh network...")
            self.mesh = MeshNetwork(
                self.node_id,
                self.api_url,
                self.headers,
                max_neighbors=MAX_NEIGHBORS
            )
            await self.mesh.start()
        
        # Start all loops
        logger.info("Agent started. Press Ctrl+C to stop.")
        
        try:
            await asyncio.gather(
                self.heartbeat_loop(),
                self.task_loop(),
                self.mesh_loop()
            )
        except KeyboardInterrupt:
            logger.info("Shutting down...")
            self.running = False
            
            if self.mesh:
                await self.mesh.stop()


def main():
    """Entry point"""
    agent = CloudLinkAgent()
    
    try:
        asyncio.run(agent.run())
    except KeyboardInterrupt:
        logger.info("Agent stopped")
    except Exception as e:
        logger.error(f"Fatal error: {e}", exc_info=True)
        return 1
    
    return 0


if __name__ == "__main__":
    exit(main())
