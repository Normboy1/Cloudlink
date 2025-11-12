import boto3
import os
import json
import time
from boto3.dynamodb.conditions import Attr

dynamodb = boto3.resource('dynamodb')
tasks_table = dynamodb.Table(os.environ['TASKS_TABLE'])

def handler(event, context):
    """Request a task for a node to execute"""
    try:
        body = json.loads(event.get('body', '{}'))
        node_id = body.get('nodeId')
        
        if not node_id:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "nodeId required"})
            }
        
        # Query for queued tasks using GSI
        response = tasks_table.query(
            IndexName='StatusIndex',
            KeyConditionExpression='#s = :status',
            ExpressionAttributeNames={'#s': 'status'},
            ExpressionAttributeValues={':status': 'queued'},
            Limit=1,
            ScanIndexForward=True  # Oldest first
        )
        
        items = response.get('Items', [])
        
        if not items:
            return {
                "statusCode": 200,
                "headers": cors_headers(),
                "body": json.dumps({"task": None})
            }
        
        task = items[0]
        now = int(time.time())
        
        # Assign task to node
        tasks_table.update_item(
            Key={'taskId': task['taskId']},
            UpdateExpression="SET #s = :status, assignedNodeId = :node, updatedAt = :updated",
            ExpressionAttributeNames={'#s': 'status'},
            ExpressionAttributeValues={
                ':status': 'assigned',
                ':node': node_id,
                ':updated': now
            }
        )
        
        # Update task object
        task['status'] = 'assigned'
        task['assignedNodeId'] = node_id
        task['updatedAt'] = now
        
        # Convert Decimal to float for JSON serialization
        task = convert_decimals(task)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({"task": task})
        }
        
    except Exception as e:
        print(f"Error: {str(e)}")
        return {
            "statusCode": 500,
            "headers": cors_headers(),
            "body": json.dumps({"error": str(e)})
        }

def convert_decimals(obj):
    """Convert Decimal objects to float for JSON serialization"""
    if isinstance(obj, list):
        return [convert_decimals(i) for i in obj]
    elif isinstance(obj, dict):
        return {k: convert_decimals(v) for k, v in obj.items()}
    elif isinstance(obj, Decimal):
        return float(obj)
    else:
        return obj

def cors_headers():
    return {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Headers": "*",
        "Access-Control-Allow-Methods": "*"
    }

class Decimal:
    """Placeholder for boto3.dynamodb.types.Decimal"""
    pass

# Import actual Decimal
from decimal import Decimal
