#!/usr/bin/env python3
"""
Simple script to submit tasks to CloudLink Mini
"""
import requests
import sys

API_URL = "https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod"

def create_task(filename, task_type="sha256"):
    """Create a task and get upload URL"""
    response = requests.post(
        f"{API_URL}/tasks",
        json={
            "type": task_type,
            "filename": filename,
            "contentType": "text/plain"
        }
    )
    response.raise_for_status()
    return response.json()

def upload_file(upload_url, filepath):
    """Upload file to S3"""
    with open(filepath, 'rb') as f:
        response = requests.put(
            upload_url,
            data=f,
            headers={'Content-Type': 'text/plain'}
        )
    response.raise_for_status()
    print(f"✅ File uploaded successfully")

def list_tasks():
    """List all tasks"""
    response = requests.get(f"{API_URL}/tasks")
    response.raise_for_status()
    return response.json()

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python submit-task.py <filepath> [task_type]")
        print("Example: python submit-task.py myfile.txt sha256")
        sys.exit(1)
    
    filepath = sys.argv[1]
    task_type = sys.argv[2] if len(sys.argv) > 2 else "sha256"
    
    print(f"📤 Creating {task_type} task for {filepath}...")
    
    # Create task
    result = create_task(filepath, task_type)
    task_id = result['taskId']
    upload_url = result['uploadUrl']
    
    print(f"✅ Task created: {task_id}")
    print(f"📤 Uploading file...")
    
    # Upload file
    upload_file(upload_url, filepath)
    
    print(f"✅ Task submitted successfully!")
    print(f"🔍 Task ID: {task_id}")
    print(f"📊 Check status: curl {API_URL}/tasks")
