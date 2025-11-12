import boto3
import os
import json
import time
import uuid

dynamodb = boto3.resource('dynamodb')
s3 = boto3.client('s3')
tasks_table = dynamodb.Table(os.environ['TASKS_TABLE'])
bucket_name = os.environ['BUCKET_NAME']

def handler(event, context):
    """Create a new task with pre-signed upload URL"""
    try:
        body = json.loads(event.get('body', '{}'))
        
        task_type = body.get('type', 'sha256')
        filename = body.get('filename', 'input.bin')
        
        # Validate task type
        valid_types = ['sha256', 'resize']
        if task_type not in valid_types:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": f"Invalid task type. Must be one of: {valid_types}"})
            }
        
        now = int(time.time())
        task_id = str(uuid.uuid4())
        
        # Generate S3 keys
        input_key = f"inputs/{task_id}/{filename}"
        output_key = f"outputs/{task_id}/output"
        
        # Generate pre-signed URL for upload
        upload_url = s3.generate_presigned_url(
            'put_object',
            Params={
                'Bucket': bucket_name,
                'Key': input_key,
                'ContentType': body.get('contentType', 'application/octet-stream')
            },
            ExpiresIn=300  # 5 minutes
        )
        
        # Generate pre-signed URL for download
        download_url = s3.generate_presigned_url(
            'get_object',
            Params={
                'Bucket': bucket_name,
                'Key': input_key
            },
            ExpiresIn=3600  # 1 hour
        )
        
        # Create task
        item = {
            'taskId': task_id,
            'type': task_type,
            'status': 'queued',
            'assignedNodeId': None,
            'inputKey': input_key,
            'inputUrl': download_url,
            'outputKey': output_key,
            'createdAt': now,
            'updatedAt': now,
            'error': None
        }
        
        tasks_table.put_item(Item=item)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "taskId": task_id,
                "uploadUrl": upload_url,
                "message": "Upload your file to the uploadUrl, then the task will be queued"
            })
        }
        
    except Exception as e:
        print(f"Error: {str(e)}")
        return {
            "statusCode": 500,
            "headers": cors_headers(),
            "body": json.dumps({"error": str(e)})
        }

def cors_headers():
    return {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Headers": "*",
        "Access-Control-Allow-Methods": "*"
    }
