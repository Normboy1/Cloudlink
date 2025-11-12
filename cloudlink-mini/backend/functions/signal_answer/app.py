import boto3
import os
import json
import time
import uuid

dynamodb = boto3.resource('dynamodb')
signals_table = dynamodb.Table(os.environ['SIGNALS_TABLE'])

def handler(event, context):
    """Store WebRTC answer for signaling"""
    try:
        body = json.loads(event.get('body', '{}'))
        
        from_node = body.get('fromNodeId')
        to_node = body.get('toNodeId')
        sdp = body.get('sdp')
        ice = body.get('ice', [])
        
        if not all([from_node, to_node, sdp]):
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "fromNodeId, toNodeId, and sdp required"})
            }
        
        now = int(time.time())
        signal_id = str(uuid.uuid4())
        
        # Store signal
        item = {
            'toNodeId': to_node,
            'timestamp': now,
            'signalId': signal_id,
            'fromNodeId': from_node,
            'kind': 'answer',
            'sdp': sdp,
            'ice': ice,
            'ttl': now + 300  # 5 minutes TTL
        }
        
        signals_table.put_item(Item=item)
        
        return {
            "statusCode": 200,
            "headers": cors_headers(),
            "body": json.dumps({
                "ok": True,
                "signalId": signal_id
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
