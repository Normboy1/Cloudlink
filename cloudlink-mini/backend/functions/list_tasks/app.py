import boto3
import os
import json
from decimal import Decimal

dynamodb = boto3.resource('dynamodb')
tasks_table = dynamodb.Table(os.environ['TASKS_TABLE'])

def handler(event, context):
    """List tasks, optionally filtered by status"""
    try:
        params = event.get('queryStringParameters', {}) or {}
        status = params.get('status')
        
        if status:
            # Query by status using GSI
            response = tasks_table.query(
                IndexName='StatusIndex',
                KeyConditionExpression='#s = :status',
                ExpressionAttributeNames={'#s': 'status'},
                ExpressionAttributeValues={':status': status},
                ScanIndexForward=False,  # Newest first
                Limit=100
            )
        else:
            # Scan all tasks
            response = tasks_table.scan(Limit=100)
        
        items = response.get('Items', [])
        
        # Convert Decimal to native types
        items = convert_decimals(items)
        
        # Sort by createdAt descending
        items.sort(key=lambda x: x.get('createdAt', 0), reverse=True)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "tasks": items,
                "count": len(items)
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
