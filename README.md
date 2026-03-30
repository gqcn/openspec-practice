# OpenSpec-Practice

一个使用 [OpenSpec](https://github.com/gqcn/openspec) 规范进行实践的 Go 语言管理后台系统，采用前后端分离架构。

## 项目简介

OpenSpec-Practice 是一个基于 OpenSpec 规范开发的全栈管理后台系统示例项目。项目展示了如何使用 OpenSpec 工作流进行需求分析、设计、开发、测试和文档管理的完整流程。

### 核心特性

- **OpenSpec 工作流**: 采用 Specification-Driven Development (SDD) 驱动开发，需求文档、设计文档、任务清单全程追踪
- **前后端分离**: 后端 GoFrame v2 + 前端 Vue 3 (Vben5) 架构，支持独立部署和单体部署
- **完整权限体系**: 用户管理、部门管理、岗位管理、菜单权限、按钮权限
- **系统监控**: 在线用户、服务器监控、操作日志、登录日志
- **文件管理**: 文件上传下载、Excel 导入导出
- **通知公告**: 富文本编辑器、消息中心

## 技术栈

### 后端

- **框架**: [GoFrame v2](https://goframe.org/) - Go 语言企业级开发框架
- **数据库**: MySQL 8.0+
- **认证**: JWT Token
- **API 文档**: OpenAPI 3.0 (Swagger)

### 前端

- **框架**: [Vue 3](https://vuejs.org/) + [Vben5](https://vben.pro/) (Ant Design Vue)
- **构建工具**: Vite + Turborepo (pnpm monorepo)
- **UI 组件**: Ant Design Vue
- **状态管理**: Pinia
- **E2E 测试**: Playwright

## 目录结构

```text
apps/
  practice-core/     → GoFrame 后端源码
    api/             → 请求/响应 DTO（g.Meta 路由定义）
    internal/        → 后端核心代码实现
      cmd/           → 服务启动 & 路由注册
      consts/        → 全局常量定义
      controller/    → HTTP 控制器
      dao/           → 数据访问层（gf gen dao 自动生成）
      model/         → 数据模型
      service/       → 业务逻辑层
    manifest/        → 交付清单
      config/        → 后端配置文件
      sql/           → DDL + Seed DML（版本 SQL 文件）
  practice-vben/     → Vben5 前端（pnpm monorepo）
    apps/web-antd/   → 主应用（Ant Design Vue）
    packages/        → 共享库
hack/
  tests/             → E2E 测试（Playwright）
openspec/
  changes/           → OpenSpec 变更记录
  specs/             → 增量规范文档
```

## 快速开始

### 环境要求

- Go 1.25+
- Node.js 20.19+
- pnpm 10+
- MySQL 8.0+

### 安装与运行

```bash
# 1. 克隆项目
git clone https://github.com/gqcn/openspec-practice.git
cd openspec-practice

# 2. 初始化数据库（创建数据库并执行 DDL + Seed 数据）
make init

# 3. 启动开发服务器（前端:5666, 后端:8080）
make dev

# 4. 查看服务状态
make status
```

访问 http://localhost:5666 进入系统，默认账号：`admin` / `admin123`

### 常用命令

```bash
make dev       # 启动前后端开发服务器
make stop      # 停止所有服务
make status    # 查看服务状态
make test      # 运行完整 E2E 测试
make init      # 初始化数据库
make mock      # 加载 Mock 演示数据
make build     # 构建单体二进制
```

## 开发流程

本项目采用 OpenSpec 工作流进行开发：

1. **探索需求**: 使用 `/opsx:explore` 进行需求分析和方案设计
2. **创建提案**: 使用 `/opsx:propose` 生成变更提案文档
3. **实现功能**: 使用 `/opsx:apply` 按任务清单执行开发
4. **处理反馈**: 使用 `/openspec-feedback` 处理问题和改进
5. **归档变更**: 使用 `/opsx:archive` 完成变更归档

详细规范请参考 [CLAUDE.md](./CLAUDE.md)

## 功能模块

| 模块 | 功能描述 |
|------|---------|
| 用户管理 | 用户增删改查、分配角色、重置密码、导入导出 |
| 部门管理 | 部门树形结构、部门编码唯一性校验 |
| 岗位管理 | 岗位增删改查、岗位编码唯一性校验 |
| 字典管理 | 字典类型和字典数据管理、Excel 导入导出 |
| 参数设置 | 系统参数配置、键值对管理 |
| 通知公告 | 富文本公告发布、消息中心 |
| 操作日志 | 用户操作记录查询、导出 |
| 登录日志 | 用户登录记录查询、导出 |
| 在线用户 | 查看在线用户、强制下线 |
| 服务器监控 | CPU/内存/磁盘/网络监控、多节点支持 |
| 系统信息 | 项目信息、运行时信息、技术栈展示 |
| 文件管理 | 文件上传下载、Excel 模板管理 |

## 许可证

[MIT](./LICENSE)

## 相关链接

- [OpenSpec 规范](https://github.com/gqcn/openspec)
- [GoFrame 框架](https://goframe.org/)
- [Vben Admin](https://vben.pro/)