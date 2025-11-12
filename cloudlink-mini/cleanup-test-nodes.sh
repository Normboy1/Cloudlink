#!/bin/bash
set -e

echo "🗑️  Removing test nodes from DynamoDB..."
echo ""

TABLE_NAME="ccn-NodesTable"
REGION="us-east-1"

# Test node IDs to remove
TEST_NODES=(
    "test"
    "37f7e1dd-8c74-4632-a760-653f9d43a796"
)

for NODE_ID in "${TEST_NODES[@]}"; do
    echo "Deleting node: $NODE_ID"
    aws dynamodb delete-item \
        --table-name "$TABLE_NAME" \
        --key "{\"nodeId\": {\"S\": \"$NODE_ID\"}}" \
        --region "$REGION" 2>&1 && echo "  ✅ Deleted" || echo "  ⚠️  Failed or already deleted"
done

echo ""
echo "✅ Cleanup complete!"
echo ""
echo "Verify:"
echo "  curl -s https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod/nodes | python3 -m json.tool"
