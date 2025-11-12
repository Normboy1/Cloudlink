import boto3
import os
import json
import time
import uuid
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
nodes_table = dynamodb.Table(os.environ['NODES_TABLE'])

def handler(event, context):
    """Register a new node or update existing node"""
    try:
        body = json.loads(event.get('body', '{}'))
        
        # Generate or use existing node ID
        node_id = body.get('nodeId') or str(uuid.uuid4())
        
        # Create node item
        now = int(time.time())
        item = {
            'nodeId': node_id,
            'hostname': body.get('hostname', ''),
            'ip': body.get('ip', ''),
            'cpuPct': Decimal(str(body.get('cpuPct', 0.0))),
            'memFreeMB': body.get('memFreeMB', 0),
            'diskFreeGB': body.get('diskFreeGB', 0),
            'upSince': now,
            'lastSeen': now,
            'status': 'online',
            'neighbors': body.get('neighbors', []),
            'rttMs': body.get('rttMs', 0),
            'publicKey': body.get('publicKey', ''),
            'ttl': now + 86400  # 24 hours TTL
        }
        
        # Store in DynamoDB
        nodes_table.put_item(Item=item)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "nodeId": node_id,
                "message": "Node registered successfully"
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
