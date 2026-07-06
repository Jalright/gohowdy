# GoHowdy - Go 版 Howdy 人脸认证系统

## 概述

将 Howdy (Linux Windows Hello 替代品) 从 Python + C++ 重构为纯 Go 版本。

## 技术栈

| 组件 | Go 方案 | 说明 |
|------|---------|------|
| 人脸检测 | Pigo | 纯 Go 人脸检测库 |
| 人脸识别/编码 | GoCV + OpenCV DNN | 使用 OpenFace 模型生成 128-d 特征向量 |
| 摄像头 | GoCV (VideoCapture) | V4L2 摄像头捕获 |
| 图像处理 | GoCV | CLAHE、直方图、resize、旋转 |
| 配置 | gopkg.in/gcfg.v1 | INI 配置解析 |
| PAM 模块 | Go C-shared (-buildmode=c-shared) | 导出 pam_sm_authenticate 等 |
| uinput | CGo 封装 libevdev 或 /dev/uinput 原始写入 | 发送 Enter 按键 |
| CLI | flag 标准库 | 命令行接口 |
| 模型存储 | encoding/json | JSON 格式存储人脸特征向量 |

## 项目结构

```
/data/code/gohowdy/
├── cmd/
│   ├── howdy/               # 主 CLI 入口
│   │   └── main.go
│   ├── howdy-auth/          # 认证守护进程 (由 PAM 模块调用)
│   │   └── main.go
│   └── pam-howdy/           # PAM 模块 (编译为 .so)
│       └── main.go
├── internal/
│   ├── cli/                 # CLI 子命令
│   │   ├── add.go           # 添加人脸模型
│   │   ├── clear.go         # 清除所有模型
│   │   ├── config_cmd.go    # 打开编辑器编辑配置
│   │   ├── disable.go       # 启用/禁用
│   │   ├── list.go          # 列出模型
│   │   ├── remove.go        # 删除模型
│   │   ├── set.go           # 设置配置值
│   │   ├── snap.go          # 拍摄快照
│   │   └── test.go          # 测试摄像头/识别
│   ├── camera/              # 摄像头抽象
│   │   └── capture.go
│   ├── compare/             # 核心识别引擎
│   │   └── compare.go
│   ├── config/              # 配置管理
│   │   └── config.go
│   ├── face/                # 人脸检测 + 编码
│   │   ├── detect.go        # Pigo 检测
│   │   └── encode.go        # GoCV DNN 编码
│   ├── models/              # 人脸模型存储
│   │   └── models.go
│   ├── paths/               # 路径解析
│   │   └── paths.go
│   ├── rubberstamp/         # 活体检测
│   │   ├── stamp.go         # 引擎
│   │   ├── nod.go           # 点头检测
│   │   └── hotkey.go        # 按键确认
│   └── snapshot/            # 诊断快照
│       └── snapshot.go
├── data/
│   ├── config.ini           # 默认配置文件
│   ├── pigo/                # Pigo 级联文件
│   │   └── facefinder
│   └── models/              # OpenFace 模型
│       ├── nn4.small2.v1.t7
│       └── haarcascade_frontalface_alt.xml
├── go.mod
├── Makefile
└── PLAN.md
```

## 实现阶段

### 阶段 1: 项目骨架 + 配置 + 模型存储
- [ ] 初始化 go.mod
- [x] 创建目录结构
- [ ] 实现 config 包 (INI 解析)
- [ ] 实现 paths 包 (路径解析)
- [ ] 实现 models 包 (人脸模型 JSON 存储 CRUD)
- [ ] 编写 config.ini 默认配置

### 阶段 2: 摄像头 + 人脸检测
- [ ] 实现 camera 包 (GoCV VideoCapture)
- [ ] 实现 face/detect.go (Pigo 人脸检测)
- [ ] 实现 CLAHE 预处理
- [ ] 直方图黑暗帧检测
- [ ] 帧缩放/旋转

### 阶段 3: 人脸编码 + 比对
- [ ] 实现 face/encode.go (GoCV DNN OpenFace)
- [ ] 实现 L2 距离比对
- [ ] 实现 compare 包 (认证循环)

### 阶段 4: CLI 命令
- [ ] cmd/howdy 主入口
- [ ] cli/add.go
- [ ] cli/list.go
- [ ] cli/remove.go
- [ ] cli/clear.go
- [ ] cli/disable.go
- [ ] cli/config_cmd.go
- [ ] cli/set.go
- [ ] cli/snap.go
- [ ] cli/test.go

### 阶段 5: PAM 模块
- [ ] cmd/pam-howdy (c-shared)
- [ ] internal/pam (Go PAM 逻辑)
- [ ] SSH 检测 / 合盖检测
- [ ] 认证流程
- [ ] workaround 支持
- [ ] uinput Enter 按键

### 阶段 6: 认证守护进程
- [ ] cmd/howdy-auth
- [ ] GTK 通信协议 (stdin pipe)
- [ ] 日志 / Syslog

### 阶段 7: 活体检测
- [ ] rubberstamp/stamp.go 引擎
- [ ] rubberstamp/nod.go 点头检测
- [ ] rubberstamp/hotkey.go 按键确认

### 阶段 8: 快照 + 诊断
- [ ] snapshot/snapshot.go
- [ ] 快照生成
- [ ] debug 报告

## 数据流

### 认证流程:
```
用户操作 (sudo/login)
  → PAM 调用 pam_sm_authenticate() (pam-howdy.so)
    → 检查配置(是否启用/SSH/合盖)
    → 调用 howdy-auth <username>
      → 打开摄像头
      → 循环: 读取帧 → CLAHE → 直方图(黑暗检测) → Pigo检测人脸 → GoCV DNN 编码
      → 128-d 向量 vs 存储向量 L2 距离比对
      → 匹配成功 → 活体检测 → exit(0)
      → 超时 → exit(11)
    → PAM 处理结果 (success / fallback to password)
```

### CLI 数据流:
```
howdy add <label>
  → 解析参数，获取用户
  → 打开摄像头
  → 检测人脸，计算编码
  → 保存到 /etc/howdy/models/<user>.dat (JSON)

howdy list
  → 读取 /etc/howdy/models/<user>.dat
  → 显示 ID、时间、标签
```

## 关键接口

### Face Detector
```go
type Detector interface {
    Detect(frame gocv.Mat) ([]Face, error)
}
type Face struct {
    Row, Col, Scale int
    Quality         int
}
```

### Face Encoder
```go
type Encoder interface {
    Encode(frame gocv.Mat, face Face) ([]float64, error)
}
```

### Models Storage
```go
type Model struct {
    Time  int64       `json:"time"`
    Label string      `json:"label"`
    ID    int         `json:"id"`
    Data  [][]float64 `json:"data"`
}
```

## 依赖

- Go 1.21+
- OpenCV 4.x (libopencv-dev, libopencv-dnn-dev)
- GoCV (gocv.io/x/gocv)
- Pigo (github.com/esimov/pigo)
- PAM 开发库 (libpam0g-dev)
- libevdev 开发库 (libevdev-dev)

## 注意事项

1. PAM 模块必须编译为 C 共享库: `go build -buildmode=c-shared -o pam_howdy.so`
2. PAM 模块运行在受限环境中，需要注意信号处理和资源管理
3. 摄像头路径通过配置指定，默认 /dev/video0
4. 所有路径在编译时或通过配置文件确定
5. OpenFace 模型需要预先下载 (nn4.small2.v1.t7)
