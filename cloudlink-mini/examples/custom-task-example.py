"""
Example: Adding a Custom Task to CloudLink Mini

This example shows how to add a custom task type that performs
text analysis (word count) on uploaded files.
"""

from pathlib import Path
from typing import Tuple
import json

# Add this to agent/tasks.py in the TaskRunner class

async def task_wordcount(self, input_file: Path) -> Path:
    """
    Count words in a text file
    
    Args:
        input_file: Path to input text file
        
    Returns:
        Path to output JSON file with word count statistics
    """
    import logging
    logger = logging.getLogger(__name__)
    
    logger.info("Counting words in file...")
    
    # Read file
    try:
        content = input_file.read_text(encoding='utf-8')
    except UnicodeDecodeError:
        # Try with different encoding
        content = input_file.read_text(encoding='latin-1')
    
    # Count statistics
    words = content.split()
    lines = content.split('\n')
    chars = len(content)
    
    # Count unique words
    unique_words = set(word.lower().strip('.,!?;:') for word in words)
    
    # Find most common words
    from collections import Counter
    word_freq = Counter(word.lower().strip('.,!?;:') for word in words)
    top_10 = word_freq.most_common(10)
    
    # Build result
    result = {
        'total_words': len(words),
        'total_lines': len(lines),
        'total_chars': chars,
        'unique_words': len(unique_words),
        'avg_word_length': sum(len(w) for w in words) / len(words) if words else 0,
        'top_10_words': [{'word': w, 'count': c} for w, c in top_10]
    }
    
    # Write output
    output_file = WORK_DIR / f"{input_file.stem}_wordcount.json"
    output_file.write_text(json.dumps(result, indent=2))
    
    logger.info(f"Word count: {result['total_words']} words, {result['unique_words']} unique")
    
    return output_file


# Then update the run_task method to handle the new task type:

async def run_task(self, task: dict) -> Tuple[str, str, str]:
    """Execute a task"""
    task_type = task.get("type")
    task_id = task.get("taskId")
    
    logger.info(f"Executing task {task_id} of type {task_type}")
    
    try:
        # Download input
        input_file = await self.download_input(task)
        
        # Execute based on type
        if task_type == "sha256":
            output_file = await self.task_sha256(input_file)
        elif task_type == "resize":
            output_file = await self.task_resize(input_file)
        elif task_type == "wordcount":  # NEW TASK TYPE
            output_file = await self.task_wordcount(input_file)
        else:
            return "error", "", f"Unknown task type: {task_type}"
        
        # Upload output
        output_key = await self.upload_output(task, output_file)
        
        # Cleanup
        input_file.unlink(missing_ok=True)
        output_file.unlink(missing_ok=True)
        
        return "done", output_key, None
        
    except Exception as e:
        logger.error(f"Task execution error: {e}", exc_info=True)
        return "error", "", str(e)


# Example usage from dashboard:
"""
1. Update dashboard/src/types.ts:
   export type TaskType = 'sha256' | 'resize' | 'wordcount'

2. Update CreateTaskModal.tsx to add the new task type button

3. Create a task via API:
   POST /tasks
   {
     "type": "wordcount",
     "filename": "document.txt",
     "contentType": "text/plain"
   }

4. Upload your text file to the returned uploadUrl

5. Agent will process it and upload results to S3
"""


# Advanced example: Custom task with external API call
async def task_sentiment(self, input_file: Path) -> Path:
    """
    Analyze sentiment of text using a hypothetical API
    
    This demonstrates how to integrate external services
    """
    import aiohttp
    import os
    
    content = input_file.read_text(encoding='utf-8')
    
    # Call external API (example)
    api_key = os.getenv('SENTIMENT_API_KEY')
    async with aiohttp.ClientSession() as session:
        async with session.post(
            'https://api.example.com/sentiment',
            headers={'Authorization': f'Bearer {api_key}'},
            json={'text': content}
        ) as response:
            result = await response.json()
    
    # Write output
    output_file = WORK_DIR / f"{input_file.stem}_sentiment.json"
    output_file.write_text(json.dumps(result, indent=2))
    
    return output_file


# Example: Task with progress updates
async def task_video_process(self, input_file: Path) -> Path:
    """
    Process video file (example with progress tracking)
    
    This shows how to report progress for long-running tasks
    """
    import subprocess
    
    output_file = WORK_DIR / f"{input_file.stem}_processed.mp4"
    
    # Start ffmpeg process
    process = subprocess.Popen(
        [
            'ffmpeg',
            '-i', str(input_file),
            '-vf', 'scale=1280:720',
            '-c:v', 'libx264',
            '-crf', '23',
            str(output_file)
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        universal_newlines=True
    )
    
    # Monitor progress (simplified)
    for line in process.stderr:
        if 'time=' in line:
            # Parse progress and optionally update task status
            # via API call to a new endpoint like /tasks/{id}/progress
            logger.info(f"Progress: {line.strip()}")
    
    process.wait()
    
    if process.returncode != 0:
        raise Exception(f"FFmpeg failed with code {process.returncode}")
    
    return output_file


# Example: Distributed task that uses mesh network
async def task_distributed_hash(self, input_file: Path) -> Path:
    """
    Compute hash using distributed processing across mesh
    
    This demonstrates how to leverage the mesh network for computation
    """
    # Split file into chunks
    chunk_size = 1024 * 1024  # 1MB chunks
    content = input_file.read_bytes()
    chunks = [content[i:i+chunk_size] for i in range(0, len(content), chunk_size)]
    
    # If we have mesh peers, distribute chunks
    if hasattr(self, 'mesh') and self.mesh and self.mesh.peers:
        # Send chunks to peers via WebRTC data channels
        # Collect results
        # Combine hashes
        pass
    else:
        # Fallback to local processing
        import hashlib
        hash_result = hashlib.sha256(content).hexdigest()
    
    output_file = WORK_DIR / f"{input_file.stem}_hash.txt"
    output_file.write_text(hash_result)
    
    return output_file
