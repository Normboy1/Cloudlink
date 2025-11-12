"""
System metrics collection
"""

import logging

logger = logging.getLogger(__name__)


def get_system_metrics():
    """Get current system metrics (CPU, memory, disk)"""
    try:
        import psutil
        import shutil
        
        # CPU usage (0.5 second interval for accuracy)
        cpu_pct = psutil.cpu_percent(interval=0.5)
        
        # Memory
        mem = psutil.virtual_memory()
        mem_free_mb = int(mem.available / 1024 / 1024)
        
        # Disk (root partition)
        disk = shutil.disk_usage("/")
        disk_free_gb = int(disk.free / 1024 / 1024 / 1024)
        
        return {
            "cpuPct": round(cpu_pct, 1),
            "memFreeMB": mem_free_mb,
            "diskFreeGB": disk_free_gb
        }
        
    except ImportError:
        logger.warning("psutil not installed, returning zero metrics")
        return {
            "cpuPct": 0.0,
            "memFreeMB": 0,
            "diskFreeGB": 0
        }
    except Exception as e:
        logger.error(f"Error collecting metrics: {e}")
        return {
            "cpuPct": 0.0,
            "memFreeMB": 0,
            "diskFreeGB": 0
        }


def get_network_speed():
    """Measure network speed (optional, for future use)"""
    try:
        import psutil
        
        # Get network I/O counters
        net_io = psutil.net_io_counters()
        
        return {
            "bytesSent": net_io.bytes_sent,
            "bytesRecv": net_io.bytes_recv,
            "packetsSent": net_io.packets_sent,
            "packetsRecv": net_io.packets_recv
        }
        
    except Exception as e:
        logger.error(f"Error collecting network metrics: {e}")
        return None
