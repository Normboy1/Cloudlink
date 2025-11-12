import boto3
import os
import json
import time
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
nodes_table = dynamodb.Table(os.environ['NODES_TABLE'])

def handler(event, context):
    """Get potential peers for a node (excluding self, returning online nodes)"""
    try:
        params = event.get('queryStringParameters', {}) or {}
        node_id = params.get('nodeId')
        
        if not node_id:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "nodeId query parameter required"})
            }
        
        # Get all online nodes
        response = nodes_table.query(
            IndexName='StatusIndex',
            KeyConditionExpression='#s = :status',
            ExpressionAttributeNames={'#s': 'status'},
            ExpressionAttributeValues={':status': 'online'}
        )
        
        items = response.get('Items', [])
        
        # Filter out self and offline nodes (lastSeen > 30s ago)
        now = int(time.time())
        peers = []
        for item in items:
            if item['nodeId'] != node_id and (now - item.get('lastSeen', 0)) < 30:
                peers.append({
                    'nodeId': item['nodeId'],
                    'hostname': item.get('hostname', ''),
                    'ip': item.get('ip', ''),
                    'lastSeen': item.get('lastSeen', 0)
                })
        
        # Convert Decimal to native types
        peers = convert_decimals(peers)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "peers": peers,
                "count": len(peers)
            })
        }
        
    except Exception as e:
        print(f"Error: {str(e)}")
        return {
            "statusCode": 500,
            "headers": cors_headers(),
            "body": json.dumps({"error": str(e)})
        }

def convert_decimals(obj):
    """Convert Decimal objects to native types for JSON serialization"""
    if isinstance(obj, list):
        return [convert_decimals(i) for i in obj]
    elif isinstance(obj, dict):
        return {k: convert_decimals(v) for k, v in obj.items()}
    elif isinstance(obj, Decimal):
        if obj % 1 == 0:
            return int(obj)
        else:
            return float(obj)
    else:
        return obj

def cors_headers():
    return {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Headers": "*",
        "Access-Control-Allow-Methods": "*"
    }
