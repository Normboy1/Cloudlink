import boto3
import os
import json
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
signals_table = dynamodb.Table(os.environ['SIGNALS_TABLE'])

def handler(event, context):
    """Retrieve pending signals for a node"""
    try:
        params = event.get('queryStringParameters', {}) or {}
        node_id = params.get('nodeId')
        
        if not node_id:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "nodeId query parameter required"})
            }
        
        # Query signals for this node
        response = signals_table.query(
            KeyConditionExpression='toNodeId = :node',
            ExpressionAttributeValues={':node': node_id},
            ScanIndexForward=False,  # Newest first
            Limit=50
        )
        
        items = response.get('Items', [])
        
        # Convert Decimal to native types
        items = convert_decimals(items)
        
        # Delete retrieved signals (optional - or let TTL handle it)
        # for item in items:
        #     signals_table.delete_item(
        #         Key={'toNodeId': item['toNodeId'], 'timestamp': item['timestamp']}
        #     )
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps(items)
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
