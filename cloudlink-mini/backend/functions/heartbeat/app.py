import boto3
import os
import json
import time
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
nodes_table = dynamodb.Table(os.environ['NODES_TABLE'])

def handler(event, context):
    """Update node heartbeat and metrics"""
    try:
        body = json.loads(event.get('body', '{}'))
        node_id = body.get('nodeId')
        
        if not node_id:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "nodeId required"})
            }
        
        now = int(time.time())
        
        # Build update expression
        update_expr = "SET cpuPct = :cpu, memFreeMB = :mem, diskFreeGB = :disk, lastSeen = :ls, #s = :st, #ttl = :ttl"
        expr_attr_names = {
            '#s': 'status',
            '#ttl': 'ttl'  # ttl is a reserved keyword
        }
        expr_attr_values = {
            ':cpu': Decimal(str(body.get('cpuPct', 0.0))),
            ':mem': body.get('memFreeMB', 0),
            ':disk': body.get('diskFreeGB', 0),
            ':ls': now,
            ':st': body.get('status', 'online'),
            ':ttl': now + 86400
        }
        
        # Add neighbors if provided
        if 'neighbors' in body:
            update_expr += ", neighbors = :neighbors, rttMs = :rtt"
            expr_attr_values[':neighbors'] = body['neighbors']
            expr_attr_values[':rtt'] = body.get('rttMs', 0)
        
        # Just update - DynamoDB will create if doesn't exist
        nodes_table.update_item(
            Key={'nodeId': node_id},
            UpdateExpression=update_expr,
            ExpressionAttributeNames=expr_attr_names,
            ExpressionAttributeValues=expr_attr_values
        )
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({"ok": True})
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
