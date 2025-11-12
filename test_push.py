#!/usr/bin/env python3
import json
import base64
import hashlib
import requests
import uuid

# Test file content
test_content = b"Hello CloudNode! This is a test file."
test_b64 = base64.b64encode(test_content).decode()
test_hash = hashlib.sha256(test_content).hexdigest()
chunk_id = str(uuid.uuid4())

# Get host pubkey
hosts_resp = requests.get("http://localhost:8080/hosts")
hosts = hosts_resp.json()

if not hosts:
    print("No hosts available!")
    exit(1)

host_pubkey = hosts[0]["pubkey"]
print(f"Using host: {host_pubkey}")

# Push chunk
payload = {
    "host_pubkey": host_pubkey,
    "chunk_id": chunk_id,
    "bytes_b64": test_b64,
    "hash": test_hash,
    "owner_id": "test-user"
}

response = requests.post("http://localhost:8080/push_chunk_direct", json=payload)
result = response.json()

print(f"Response: {result}")
print(f"Chunk ID: {chunk_id}")
print(f"Expected file: ~/.cloudnode/chunks/{chunk_id}.chunk")
