#!/bin/bash

# InfluxDB 2.x API 测试脚本

echo "=== InfluxDB API 测试 ==="

# 1. 检查健康状态
echo "1. 检查健康状态:"
curl -s http://localhost:8086/health | jq '.'

# 2. 获取认证令牌 (使用默认的admin用户)
echo -e "\n2. 获取认证信息:"
# 注意：在生产环境中，你需要使用真实的用户名和密码
# 这里我们使用初始化时设置的用户名和密码

# 3. 创建一个简单的测试 bucket
echo -e "\n3. Ping 测试:"
curl -s http://localhost:8086/ping

echo -e "\n=== 测试完成 ==="

echo -e "\n你可以使用以下命令来停止 InfluxDB:"
echo "docker-compose -f docker-compose.yml down"