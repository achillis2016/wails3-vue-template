# Changelog

所有重要变更将记录在此文件中。

格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)。

## [Unreleased]

### Added
- 模板初始化脚本 `rename.sh`，一键替换项目名
- 前端 API 封装层，统一错误处理

### Changed
- todo 页面改用 `todoApi` 封装，使用 bindings 生成的 `Todo` 类型
- AutoMigrate 中注册 `User` 模型

### Added (docs)
- README / README_CN 添加项目说明：本项目仅为简单示例，未引入 Ant Design Vue 等第三方 UI 库，使用者可自行添加
- README 补充 `rename.sh` 模板初始化说明
- API 目录按模块拆分：`api/todo.ts` / `api/utils.ts` / `api/index.ts`（统一 re-export）
