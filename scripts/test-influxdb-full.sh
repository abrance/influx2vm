#!/bin/bash

# InfluxDB 2.x 完整测试脚本

echo "=== InfluxDB 2.x 完整测试 ==="

# 设置环境变量
INFLUXDB_URL="http://localhost:8086"
ORG="myorg"
BUCKET="mybucket"

echo "1. 检查 InfluxDB 健康状态:"
curl -s $INFLUXDB_URL/health | jq '.'

echo -e "\n2. Ping InfluxDB:"
curl -s -o /dev/null -w "Response Code: %{http_code}\n" $INFLUXDB_URL/ping

echo -e "\n3. 获取 InfluxDB 版本信息:"
curl -s -o /dev/null -w "Version: %{header_json}" $INFLUXDB_URL/ping -v 2>&1 | grep -o '"X-Influxdb-Version":"[^"]*"' || echo "Version header not found"

echo -e "\n4. 准备进行数据写入测试 (需要认证令牌):"
echo "要进行完整的 API 测试，请按以下步骤操作："
echo "1. 访问 http://localhost:8086"
echo "2. 使用用户名 'admin' 和密码 'admin123' 登录"
echo "3. 在 UI 中创建一个 API 令牌"
echo "4. 使用该令牌进行数据写入和查询操作"

echo -e "\n=== 常用管理命令 ==="
echo "启动 InfluxDB: docker-compose -f docker-compose.yml up -d"
echo "停止 InfluxDB: docker-compose -f docker-compose.yml down"
echo "查看日志: docker-compose -f docker-compose.yml logs -f"
echo "查看状态: docker-compose -f docker-compose.yml ps"

echo -e "\n=== 测试完成 ==="