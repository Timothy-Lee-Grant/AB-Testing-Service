#!/bin/bash

echo "🧪 Testing Feature Flag Service System"
echo "======================================"

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s http://localhost:8081/health | jq -r '.status'
echo ""

# Test flag evaluation
echo "2. Testing flag evaluation..."
echo "   - Admin user (whitelist):"
curl -s "http://localhost:8081/api/v1/flags/new-ui?userId=admin" | jq -r '.enabled'
echo "   - Legacy user (blacklist):"
curl -s "http://localhost:8081/api/v1/flags/new-ui?userId=legacy-user" | jq -r '.enabled'
echo "   - Random user (percentage):"
curl -s "http://localhost:8081/api/v1/flags/dark-mode?userId=random-user" | jq -r '.enabled'
echo ""

# Test flag listing
echo "3. Testing flag listing..."
curl -s http://localhost:8081/api/v1/flags | jq -r '.[].flag_key' | head -3
echo ""

# Test flag creation
echo "4. Testing flag creation..."
curl -s -X POST http://localhost:8081/api/v1/flags \
  -H "Content-Type: application/json" \
  -d '{
    "flag_key": "system-test",
    "name": "System Test Flag",
    "description": "Flag created during system testing",
    "enabled": true,
    "rollout_percentage": 50,
    "user_whitelist": ["test-admin"],
    "user_blacklist": []
  }' | jq -r '.flag_key'
echo ""

# Test statistics
echo "5. Testing statistics..."
curl -s http://localhost:8081/api/v1/flags/stats | jq -r '.[0].flag_key'
echo ""

# Test frontend
echo "6. Testing frontend..."
if curl -s http://localhost:3000 > /dev/null; then
    echo "   ✅ Frontend is running"
else
    echo "   ❌ Frontend is not responding"
fi

echo ""
echo "🎉 System test completed!"
echo ""
echo "📊 Service Status:"
echo "   - Backend API: http://localhost:8081"
echo "   - Frontend UI: http://localhost:3000"
echo "   - API Docs: http://localhost:8081/swagger"
echo ""
echo "🔧 Test Commands:"
echo "   - Health: curl http://localhost:8081/health"
echo "   - List flags: curl http://localhost:8081/api/v1/flags"
echo "   - Evaluate flag: curl 'http://localhost:8081/api/v1/flags/new-ui?userId=admin'"
