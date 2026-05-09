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
