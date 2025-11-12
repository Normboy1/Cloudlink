import boto3
import os
import json
import time

dynamodb = boto3.resource('dynamodb')
tasks_table = dynamodb.Table(os.environ['TASKS_TABLE'])

def handler(event, context):
    """Mark a task as complete or failed"""
    try:
        body = json.loads(event.get('body', '{}'))
        task_id = body.get('taskId')
        
        if not task_id:
            return {
                "statusCode": 400,
                "headers": cors_headers(),
                "body": json.dumps({"error": "taskId required"})
            }
        
        now = int(time.time())
        status = body.get('status', 'done')
        
        # Update task
        update_expr = "SET #s = :status, updatedAt = :updated"
        expr_attr_names = {'#s': 'status'}
        expr_attr_values = {
            ':status': status,
            ':updated': now
        }
        
        # Add output key if provided
        if 'outputKey' in body and body['outputKey']:
            update_expr += ", outputKey = :output"
            expr_attr_values[':output'] = body['outputKey']
        
        # Add error if provided
        if 'error' in body and body['error']:
            update_expr += ", #err = :error"
            expr_attr_names['#err'] = 'error'
            expr_attr_values[':error'] = body['error']
        
        tasks_table.update_item(
            Key={'taskId': task_id},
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
