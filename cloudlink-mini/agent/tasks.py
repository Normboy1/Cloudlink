"""
Task execution engine
"""

import hashlib
import logging
import os
import boto3
from pathlib import Path
from typing import Tuple

logger = logging.getLogger(__name__)

WORK_DIR = Path("work")


class TaskRunner:
    """Execute tasks assigned to this node"""
    
    def __init__(self, api_url: str, headers: dict):
        self.api_url = api_url
        self.headers = headers
        
        # Ensure work directory exists
        WORK_DIR.mkdir(exist_ok=True)
    
    async def run_task(self, task: dict) -> Tuple[str, str, str]:
        """
        Execute a task
        
        Returns:
            (status, output_key, error)
        """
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
    
    async def download_input(self, task: dict) -> Path:
        """Download input file from S3 via pre-signed URL"""
        import requests
        
        input_url = task.get("inputUrl")
        if not input_url:
            raise ValueError("No inputUrl in task")
        
        task_id = task.get("taskId")
        input_file = WORK_DIR / f"{task_id}_input.bin"
        
        logger.info(f"Downloading input from {input_url[:50]}...")
        
        response = requests.get(input_url, timeout=60)
        response.raise_for_status()
        
        input_file.write_bytes(response.content)
        logger.info(f"Downloaded {len(response.content)} bytes")
        
        return input_file
    
    async def upload_output(self, task: dict, output_file: Path) -> str:
        """Upload output file to S3"""
        import requests
        
        output_key = task.get("outputKey")
        if not output_key:
            raise ValueError("No outputKey in task")
        
        # Get bucket name from environment or extract from output key
        bucket_name = os.getenv("BUCKET_NAME")
        
        if bucket_name:
            # Use boto3 to upload
            s3 = boto3.client('s3')
            s3.upload_file(str(output_file), bucket_name, output_key)
            logger.info(f"Uploaded output to s3://{bucket_name}/{output_key}")
        else:
            # For MVP, we'll need to request a pre-signed upload URL
            # This would require an additional API endpoint
            # For now, just log the output locally
            logger.warning("BUCKET_NAME not set, output saved locally only")
            logger.info(f"Output saved to: {output_file}")
        
        return output_key
    
    async def task_sha256(self, input_file: Path) -> Path:
        """Compute SHA256 hash of input file"""
        logger.info("Computing SHA256 hash...")
        
        # Read file and compute hash
        content = input_file.read_bytes()
        hash_hex = hashlib.sha256(content).hexdigest()
        
        # Write hash to output file
        output_file = WORK_DIR / f"{input_file.stem}_output.txt"
        output_file.write_text(hash_hex)
        
        logger.info(f"SHA256: {hash_hex}")
        
        return output_file
    
    async def task_resize(self, input_file: Path) -> Path:
        """Resize image to 512x512"""
        try:
            from PIL import Image
        except ImportError:
            raise ImportError("Pillow not installed. Run: pip install Pillow")
        
        logger.info("Resizing image to 512x512...")
        
        # Open and resize image
        img = Image.open(input_file)
        img.thumbnail((512, 512), Image.Resampling.LANCZOS)
        
        # Save output
        output_file = WORK_DIR / f"{input_file.stem}_output.jpg"
        img.save(output_file, "JPEG", quality=85)
        
        logger.info(f"Resized to {img.size}")
        
        return output_file


# Custom task example
async def custom_task_example(input_file: Path) -> Path:
    """
    Example custom task
    
    Add your own task logic here and register it in the TaskRunner
    """
    output_file = WORK_DIR / f"{input_file.stem}_custom.txt"
    
    # Your custom logic here
    result = f"Processed {input_file.name}"
    output_file.write_text(result)
    
    return output_file
