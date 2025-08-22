# InfluxDB 2.x Docker Compose Setup

这个目录包含了使用 Docker Compose 运行 InfluxDB 2.x 的配置文件和测试脚本。

## 目录结构

- `deployments/docker-compose.yml` - Docker Compose 配置文件
- `scripts/test-influxdb.sh` - 基本的 API 测试脚本
- `scripts/test-influxdb-full.sh` - 完整的 API 测试脚本

## 快速开始

1. 启动 InfluxDB:
   ```bash
   docker-compose -f deployments/docker-compose.yml up -d
   ```

2. 访问 InfluxDB UI:
   打开浏览器访问 http://localhost:8086
   - 用户名: admin
   - 密码: admin123
   - 组织: myorg
   - Bucket: mybucket

3. 运行测试脚本:
   ```bash
   # 基本测试
   ./scripts/test-influxdb.sh
   
   # 完整测试
   ./scripts/test-influxdb-full.sh
   ```

## 管理命令

- 启动: `docker-compose -f deployments/docker-compose.yml up -d`
- 停止: `docker-compose -f deployments/docker-compose.yml down`
- 查看日志: `docker-compose -f deployments/docker-compose.yml logs -f`
- 查看状态: `docker-compose -f deployments/docker-compose.yml ps`

## 默认配置

- 端口: 8086
- 用户名: admin
- 密码: admin123
- 组织: myorg
- Bucket: mybucket
- 数据保留: 1周

## 资源限制

该配置已经优化以使用较少的系统资源，适合开发和测试环境。