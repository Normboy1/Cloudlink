#!/bin/bash
set -e

echo "🚀 Deploying CloudLink Dashboard to Vercel..."
echo ""

# Check if logged in
if ! vercel whoami > /dev/null 2>&1; then
    echo "⚠️  Not logged in to Vercel"
    echo "Please login first:"
    echo "  vercel login"
    exit 1
fi

echo "✅ Logged in to Vercel"
echo ""

# Build the project
echo "📦 Building dashboard..."
npm run build

echo ""
echo "🚀 Deploying to Vercel..."
echo ""

# Deploy to production
vercel --prod --yes

echo ""
echo "════════════════════════════════════════════════"
echo "✅ Deployment complete!"
echo "════════════════════════════════════════════════"
echo ""
echo "Your dashboard is now live!"
echo ""
echo "📊 Dashboard features:"
echo "   • Real-time node monitoring"
echo "   • Task submission interface"
echo "   • Mesh topology visualization"
echo "   • Task history and status"
echo ""
echo "🌐 Anyone can now:"
echo "   • View all nodes"
echo "   • Submit tasks"
echo "   • Monitor the network"
echo ""
