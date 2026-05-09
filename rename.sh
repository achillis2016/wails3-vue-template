#!/bin/bash
# ============================================================
# 模板初始化脚本 — 将项目中所有 demo01 替换为指定新项目名
# 用法: ./rename.sh <new-project-name>
# 示例: ./rename.sh myawesomeapp
# ============================================================

set -e

OLD_NAME="demo01"

if [ -z "$1" ]; then
  echo "用法: $0 <new-project-name>"
  exit 1
fi

NEW_NAME="$1"

# 校验项目名称（仅允许字母、数字、下划线、连字符）
if ! echo "$NEW_NAME" | grep -qE '^[a-zA-Z0-9_-]+$'; then
  echo "错误: 项目名称只能包含字母、数字、下划线和连字符"
  exit 1
fi

echo "将 '$OLD_NAME' 替换为 '$NEW_NAME' ..."

# ---- Go 模块名 ----
sed -i "s|module $OLD_NAME|module $NEW_NAME|g" go.mod

# ---- import 路径（所有 .go 文件）----
find . -name "*.go" -not -path "./.git/*" -exec sed -i "s|\"$OLD_NAME/|\"$NEW_NAME/|g" {} +

# ---- main.go 中的 App Name / 窗口 Title / 托盘 Tooltip ----
sed -i "s/Name:        \"$OLD_NAME\"/Name:        \"$NEW_NAME\"/g" main.go
sed -i "s/Title:  \"$OLD_NAME\"/Title:  \"$NEW_NAME\"/g" main.go
sed -i "s/tray.SetTooltip(\"$OLD_NAME\")/tray.SetTooltip(\"$NEW_NAME\")/g" main.go

# ---- 前端 App.vue 显示名 ----
sed -i "s/<span class=\"app-name\">$OLD_NAME<\/span>/<span class=\"app-name\">$NEW_NAME<\/span>/g" frontend/src/App.vue

# ---- 前端 pages / api / stores 中的 bindings import ----
find frontend/src -name "*.ts" -o -name "*.vue" | xargs sed -i "s|@bindings/$OLD_NAME/|@bindings/$NEW_NAME/|g"

# ---- build/windows/info.json ----
sed -i "s/\"ProductName\": \"$OLD_NAME\"/\"ProductName\": \"$NEW_NAME\"/g" build/windows/info.json 2>/dev/null || true
sed -i "s/\"InternalName\": \"$OLD_NAME\"/\"InternalName\": \"$NEW_NAME\"/g" build/windows/info.json 2>/dev/null || true
sed -i "s/\"OriginalFilename\": \"$OLD_NAME\"/\"OriginalFilename\": \"$NEW_NAME\"/g" build/windows/info.json 2>/dev/null || true

# ---- build/windows/wails.exe.manifest ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/windows/wails.exe.manifest 2>/dev/null || true

# ---- build/windows/msix/ ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/windows/msix/template.xml 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/windows/msix/app_manifest.xml 2>/dev/null || true

# ---- build/windows/nsis/ ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/windows/nsis/wails_tools.nsh 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/windows/nsis/project.nsi 2>/dev/null || true

# ---- build/linux/ ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/linux/nfpm/nfpm.yaml 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/linux/desktop 2>/dev/null || true

# ---- build/darwin/ ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/darwin/Info.plist 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/darwin/Info.dev.plist 2>/dev/null || true

# ---- build/ios/ ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/ios/project.pbxproj 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/ios/build.sh 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/ios/LaunchScreen.storyboard 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/ios/Info.plist 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/ios/Info.dev.plist 2>/dev/null || true

# ---- Taskfile.yml ----
sed -i "s|$OLD_NAME|$NEW_NAME|g" Taskfile.yml 2>/dev/null || true
sed -i "s|$OLD_NAME|$NEW_NAME|g" build/Taskfile.yml 2>/dev/null || true

# ---- README / CLAUDE.md 中的引用 ----
find . \( -name "README.md" -o -name "README_CN.md" -o -name "CLAUDE.md" \) \
  -not -path "./.git/*" \
  -exec sed -i "s|$OLD_NAME|$NEW_NAME|g" {} +

# ---- Go bindings 目录名（需 mv）----
if [ -d "frontend/bindings/$OLD_NAME" ]; then
  mv "frontend/bindings/$OLD_NAME" "frontend/bindings/$NEW_NAME"
fi

echo ""
echo "替换完成！请执行以下操作确认一切正常:"
echo "  1. go mod tidy"
echo "  2. wails3 generate bindings -d frontend/bindings -clean=true -ts ./..."
echo "  3. wails3 dev"
