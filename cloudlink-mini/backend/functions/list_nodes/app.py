import boto3
import os
import json
import time
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
nodes_table = dynamodb.Table(os.environ['NODES_TABLE'])

# Node is considered online if heartbeat within last 5 minutes (300 seconds)
# Increased threshold to handle heartbeat failures gracefully
ONLINE_THRESHOLD = 300

def handler(event, context):
    """List all nodes"""
    try:
        # Scan all nodes (for MVP - use pagination for production)
        response = nodes_table.scan()
        items = response.get('Items', [])
        
        # Convert Decimal to native types
        items = convert_decimals(items)
        
        # Filter to only online nodes (heartbeat within last 60 seconds)
        current_time = int(time.time())
        online_nodes = []
        
        for node in items:
            last_seen = node.get('lastSeen', 0)
            time_since_heartbeat = current_time - last_seen
            
            # Mark as online/offline based on heartbeat
            if time_since_heartbeat <= ONLINE_THRESHOLD:
                node['status'] = 'online'
                online_nodes.append(node)
            else:
                node['status'] = 'offline'
                # Don't include offline nodes in response
        
        # Sort by lastSeen descending
        online_nodes.sort(key=lambda x: x.get('lastSeen', 0), reverse=True)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "nodes": online_nodes,
                "count": len(online_nodes)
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
