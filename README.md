# UUID 生成器

## 功能特性

- ✅ 批量生成 UUID (支持 1 到 1,000,000 个)
- ✅ 支持 UUID v4 (随机) 和 v7 (时间有序)
- ✅ 导出为 Excel (.xlsx) 或 JSON (.json) 格式
- ✅ iOS 风格简洁界面
- ✅ 无需任何运行环境,双击即可运行

## 使用方法

1. 双击 `UUID生成器.exe` 启动程序
2. 输入要生成的 UUID 数量 (1-1,000,000)
3. 选择 UUID 版本:
   - **UUID v4**: 随机生成
   - **UUID v7**: 基于时间戳有序生成
4. 选择导出格式:
   - **Excel (.xlsx)**: 表格格式,方便编辑和查看
   - **JSON (.json)**: JSON 格式,便于程序读取
5. 点击"生成并导出"按钮
6. 选择保存位置,即可完成导出

## 系统要求

- Windows 10 / 11
- 无需安装任何依赖或运行环境
- 首次运行可能需要安装 WebView2 (系统会自动提示)

## 文件说明

- `UUID生成器.exe` - 主程序文件 (13MB)
- `uuid-generator/` - 源代码目录

## 技术实现

- 后端: Go 1.24
- 桌面框架: Wails v2
- 前端: HTML + CSS + JavaScript (Vanilla)
- UI 风格: iOS 官网简洁设计
- Excel 支持: excelize v2
- UUID 生成: google/uuid

## 注意事项

- 生成大量 UUID (如 100 万个) 可能需要几秒钟
- 生成的文件会保存到您选择的位置
- Excel 文件会包含表头 "UUID"
- JSON 文件包含 count 和 uuids 字段
