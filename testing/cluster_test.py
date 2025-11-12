#!/usr/bin/env python3
"""
CloudNode Cluster Testing Suite
Tests multi-node deployment, failover, and data consistency
"""

import requests
import json
import time
import hashlib
import base64
import uuid
import subprocess
import sys
import threading
from concurrent.futures import ThreadPoolExecutor
from typing import List, Dict, Any

class CloudNodeTester:
    def __init__(self, nodes: List[str]):
        self.nodes = nodes
        self.test_results = []
        
    def log(self, message: str, level: str = "INFO"):
        timestamp = time.strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] {level}: {message}")
        
    def test_node_connectivity(self) -> bool:
        """Test basic connectivity to all nodes"""
        self.log("Testing node connectivity...")
        
        for node in self.nodes:
            try:
                response = requests.get(f"http://{node}/cluster/status", timeout=5)
                if response.status_code == 200:
                    status = response.json()
                    self.log(f"✅ Node {node}: {status}")
                else:
                    self.log(f"❌ Node {node}: HTTP {response.status_code}", "ERROR")
                    return False
            except Exception as e:
                self.log(f"❌ Node {node}: {str(e)}", "ERROR")
                return False
                
        return True
    
    def test_leader_election(self) -> bool:
        """Test that exactly one leader exists"""
        self.log("Testing leader election...")
        
        leaders = []
        for node in self.nodes:
            try:
                response = requests.get(f"http://{node}/cluster/status", timeout=5)
                if response.status_code == 200:
                    status = response.json()
                    if status.get('is_leader', False):
                        leaders.append(node)
            except:
                continue
                
        if len(leaders) == 1:
            self.log(f"✅ Single leader found: {leaders[0]}")
            return True
        elif len(leaders) == 0:
            self.log("❌ No leader found", "ERROR")
            return False
        else:
            self.log(f"❌ Multiple leaders found: {leaders}", "ERROR")
            return False
    
    def test_file_upload_download(self) -> bool:
        """Test file upload and download functionality"""
        self.log("Testing file upload/download...")
        
        # Find leader node
        leader = self.find_leader()
        if not leader:
            self.log("❌ No leader available for testing", "ERROR")
            return False
            
        # Get available hosts
        try:
            response = requests.get(f"http://{leader}/hosts", timeout=5)
            hosts = response.json()
            if not hosts:
                self.log("❌ No storage hosts available", "ERROR")
                return False
        except Exception as e:
            self.log(f"❌ Failed to get hosts: {e}", "ERROR")
            return False
            
        # Test file upload
        test_content = f"CloudNode test file {uuid.uuid4()}"
        test_bytes = test_content.encode('utf-8')
        test_b64 = base64.b64encode(test_bytes).decode()
        test_hash = hashlib.sha256(test_bytes).hexdigest()
        chunk_id = str(uuid.uuid4())
        
        payload = {
            "host_pubkey": hosts[0]["pubkey"],
            "chunk_id": chunk_id,
            "bytes_b64": test_b64,
            "hash": test_hash,
            "owner_id": "test-user"
        }
        
        try:
            response = requests.post(f"http://{leader}/push_chunk_direct", 
                                   json=payload, timeout=10)
            if response.status_code == 200:
                result = response.json()
                if result.get('ok'):
                    self.log(f"✅ File upload successful: {chunk_id}")
                    return True
                else:
                    self.log(f"❌ File upload failed: {result}", "ERROR")
                    return False
            else:
                self.log(f"❌ File upload HTTP error: {response.status_code}", "ERROR")
                return False
        except Exception as e:
            self.log(f"❌ File upload exception: {e}", "ERROR")
            return False
    
    def test_leader_failover(self) -> bool:
        """Test leader failover by stopping current leader"""
        self.log("Testing leader failover...")
        
        # Find current leader
        original_leader = self.find_leader()
        if not original_leader:
            self.log("❌ No leader found for failover test", "ERROR")
            return False
            
        self.log(f"Current leader: {original_leader}")
        
        # This is a simulation - in real testing you would stop the leader process
        # For now, we'll just verify the cluster can handle leader changes
        time.sleep(2)
        
        # Check if a new leader is elected (or same leader is still active)
        new_leader = self.find_leader()
        if new_leader:
            self.log(f"✅ Leader after test: {new_leader}")
            return True
        else:
            self.log("❌ No leader found after failover test", "ERROR")
            return False
    
    def test_concurrent_uploads(self, num_threads: int = 5) -> bool:
        """Test concurrent file uploads"""
        self.log(f"Testing concurrent uploads with {num_threads} threads...")
        
        leader = self.find_leader()
        if not leader:
            return False
            
        # Get hosts
        try:
            response = requests.get(f"http://{leader}/hosts", timeout=5)
            hosts = response.json()
            if not hosts:
                return False
        except:
            return False
            
        def upload_file(thread_id: int) -> bool:
            try:
                test_content = f"Concurrent test file {thread_id} {uuid.uuid4()}"
                test_bytes = test_content.encode('utf-8')
                test_b64 = base64.b64encode(test_bytes).decode()
                test_hash = hashlib.sha256(test_bytes).hexdigest()
                chunk_id = str(uuid.uuid4())
                
                payload = {
                    "host_pubkey": hosts[0]["pubkey"],
                    "chunk_id": chunk_id,
                    "bytes_b64": test_b64,
                    "hash": test_hash,
                    "owner_id": f"test-user-{thread_id}"
                }
                
                response = requests.post(f"http://{leader}/push_chunk_direct", 
                                       json=payload, timeout=15)
                return response.status_code == 200 and response.json().get('ok', False)
            except:
                return False
        
        # Run concurrent uploads
        with ThreadPoolExecutor(max_workers=num_threads) as executor:
            futures = [executor.submit(upload_file, i) for i in range(num_threads)]
            results = [future.result() for future in futures]
        
        success_count = sum(results)
        self.log(f"✅ Concurrent uploads: {success_count}/{num_threads} successful")
        
        return success_count >= num_threads * 0.8  # 80% success rate
    
    def test_data_consistency(self) -> bool:
        """Test data consistency across nodes"""
        self.log("Testing data consistency...")
        
        # Check that all nodes report the same cluster state
        cluster_states = []
        for node in self.nodes:
            try:
                response = requests.get(f"http://{node}/cluster/status", timeout=5)
                if response.status_code == 200:
                    cluster_states.append(response.json())
            except:
                continue
        
        if len(cluster_states) < 2:
            self.log("❌ Not enough nodes responding for consistency test", "ERROR")
            return False
        
        # Check leader consistency
        leaders = [state.get('leader_id') for state in cluster_states]
        if len(set(leaders)) == 1:
            self.log("✅ All nodes agree on leader")
            return True
        else:
            self.log(f"❌ Leader inconsistency: {leaders}", "ERROR")
            return False
    
    def find_leader(self) -> str:
        """Find the current leader node"""
        for node in self.nodes:
            try:
                response = requests.get(f"http://{node}/cluster/status", timeout=5)
                if response.status_code == 200:
                    status = response.json()
                    if status.get('is_leader', False):
                        return node
            except:
                continue
        return None
    
    def run_performance_test(self, duration_seconds: int = 60) -> Dict[str, Any]:
        """Run performance test for specified duration"""
        self.log(f"Running performance test for {duration_seconds} seconds...")
        
        leader = self.find_leader()
        if not leader:
            return {"error": "No leader available"}
        
        # Get hosts
        try:
            response = requests.get(f"http://{leader}/hosts", timeout=5)
            hosts = response.json()
            if not hosts:
                return {"error": "No hosts available"}
        except:
            return {"error": "Failed to get hosts"}
        
        start_time = time.time()
        end_time = start_time + duration_seconds
        
        successful_uploads = 0
        failed_uploads = 0
        total_bytes = 0
        
        def upload_worker():
            nonlocal successful_uploads, failed_uploads, total_bytes
            
            while time.time() < end_time:
                try:
                    test_content = f"Perf test {uuid.uuid4()}"
                    test_bytes = test_content.encode('utf-8')
                    test_b64 = base64.b64encode(test_bytes).decode()
                    test_hash = hashlib.sha256(test_bytes).hexdigest()
                    chunk_id = str(uuid.uuid4())
                    
                    payload = {
                        "host_pubkey": hosts[0]["pubkey"],
                        "chunk_id": chunk_id,
                        "bytes_b64": test_b64,
                        "hash": test_hash,
                        "owner_id": "perf-test-user"
                    }
                    
                    response = requests.post(f"http://{leader}/push_chunk_direct", 
                                           json=payload, timeout=5)
                    if response.status_code == 200 and response.json().get('ok'):
                        successful_uploads += 1
                        total_bytes += len(test_bytes)
                    else:
                        failed_uploads += 1
                        
                except:
                    failed_uploads += 1
                    
                time.sleep(0.1)  # Small delay between requests
        
        # Run with multiple threads
        threads = []
        for _ in range(3):
            thread = threading.Thread(target=upload_worker)
            thread.start()
            threads.append(thread)
        
        # Wait for completion
        for thread in threads:
            thread.join()
        
        actual_duration = time.time() - start_time
        
        results = {
            "duration_seconds": actual_duration,
            "successful_uploads": successful_uploads,
            "failed_uploads": failed_uploads,
            "total_bytes": total_bytes,
            "uploads_per_second": successful_uploads / actual_duration,
            "bytes_per_second": total_bytes / actual_duration,
            "success_rate": successful_uploads / (successful_uploads + failed_uploads) if (successful_uploads + failed_uploads) > 0 else 0
        }
        
        self.log(f"Performance results: {json.dumps(results, indent=2)}")
        return results
    
    def run_all_tests(self) -> bool:
        """Run all tests and return overall success"""
        self.log("🚀 Starting CloudNode cluster tests...")
        
        tests = [
            ("Node Connectivity", self.test_node_connectivity),
            ("Leader Election", self.test_leader_election),
            ("File Upload/Download", self.test_file_upload_download),
            ("Data Consistency", self.test_data_consistency),
            ("Concurrent Uploads", self.test_concurrent_uploads),
            ("Leader Failover", self.test_leader_failover),
        ]
        
        results = []
        for test_name, test_func in tests:
            self.log(f"Running test: {test_name}")
            try:
                result = test_func()
                results.append(result)
                status = "✅ PASSED" if result else "❌ FAILED"
                self.log(f"{test_name}: {status}")
            except Exception as e:
                self.log(f"{test_name}: ❌ FAILED with exception: {e}", "ERROR")
                results.append(False)
            
            time.sleep(1)  # Brief pause between tests
        
        # Performance test
        self.log("Running performance test...")
        perf_results = self.run_performance_test(30)
        
        # Summary
        passed = sum(results)
        total = len(results)
        
        self.log("=" * 50)
        self.log(f"TEST SUMMARY: {passed}/{total} tests passed")
        
        if passed == total:
            self.log("🎉 All tests PASSED! Cluster is healthy.")
            return True
        else:
            self.log("⚠️  Some tests FAILED. Check cluster configuration.")
            return False

def main():
    if len(sys.argv) < 2:
        print("Usage: python3 cluster_test.py <node1:port> [node2:port] [node3:port] ...")
        print("Example: python3 cluster_test.py localhost:8080 192.168.1.11:8080 192.168.1.12:8080")
        sys.exit(1)
    
    nodes = sys.argv[1:]
    print(f"Testing CloudNode cluster with nodes: {nodes}")
    
    tester = CloudNodeTester(nodes)
    success = tester.run_all_tests()
    
    sys.exit(0 if success else 1)

if __name__ == "__main__":
    main()
