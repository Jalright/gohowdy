# GoHowdy

Linux 人脸认证系统，[原始 Howdy](https://github.com/boltgolt/howdy) 的纯 Go 重构。与 Howdy 完全隔离，可共存。使用 **Pigo**（纯 Go）做人脸检测，**OpenCV DNN**（GoCV）做人脸编码，OpenFace 模型做 128-d 特征比对。

> 本软件使用 [OpenCode](https://opencode.ai) 进行辅助开发重构。

## 架构

```
PAM (pam_sm_authenticate) → exec gohowdy-auth <user>
                             ↓
                   compare.Engine.Run()
                     ├── 摄像头捕获 (V4L2)
                     ├── CLAHE 增强 + 直方图分析
                     ├── Pigo 人脸检测
                     ├── OpenCV DNN 编码 (128-d)
                     ├── L2 距离比对
                     └── Rubberstamp 活体检测
```

## 前置要求

- Go 1.26+
- OpenCV 4.x（完整模块，含 `opencv_dnn`）
- Linux（需 PAM 开发头文件）
- 摄像头

### OpenCV 安装

**Arch Linux**：官方仓库已升级到 OpenCV 5，需从 AUR 安装 OpenCV 4：

```bash
yay -S opencv4
```

或手动编译（仅必需模块，更快）：

```bash
# 提取源码
tar xzf opencv-4.13.0.tar.gz
cd opencv-4.13.0
cmake -B build -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX=/usr \
  -DBUILD_LIST=core,imgproc,imgcodecs,highgui,videoio,video,dnn,photo,features2d,calib3d,flann,objdetect,ml,gapi \
  -DBUILD_EXAMPLES=OFF -DBUILD_TESTS=OFF -DBUILD_JAVA=OFF \
  -DBUILD_opencv_python3=OFF -DWITH_QT=OFF -DWITH_OPENCL=OFF \
  -DWITH_VULKAN=OFF -DWITH_TBB=OFF -DWITH_FFMPEG=OFF \
  -DOPENCV_GENERATE_PKGCONFIG=ON
cmake --build build
sudo cmake --install build --prefix /usr
sudo ldconfig
```

> **注意**：若 `pkg-config --libs opencv4` 包含 `-lopencv_viz`，Makefile 已通过 pkg-config 包装脚本自动过滤。

## 快速开始（不安装到系统）

```bash
# 1. 下载 OpenFace 模型
make download-model

# 2. 编译（数据嵌入二进制，35MB）
make all

# 3. 添加人脸模型
sudo GOHOWDY_DEV=1 ./build/gohowdy add $USER

# 4. 测试摄像头
GOHOWDY_DEV=1 ./build/gohowdy snap

# 5. 测试认证
GOHOWDY_DEV=1 ./build/gohowdy test
```

环境变量：

| 变量 | 用途 | 默认值 |
|------|------|--------|
| `GOHOWDY_DEV` | `=1` 跳过 root 检查 | — |
| `GOHOWDY_DATA_DIR` | 数据目录（未设则用嵌入数据） | — |
| `GOHOWDY_CONFIG_DIR` | 配置目录 | `./config` 或 `/etc/gohowdy` |
| `GOHOWDY_MODELS_DIR` | 模型存储目录 | `$GOHOWDY_CONFIG_DIR/models` |
| `GOHOWDY_LOG_DIR` | 日志/快照目录 | `/var/log/gohowdy` |

## Arch Linux 安装

### 手动安装

```bash
git clone https://github.com/jalright/gohowdy
cd gohowdy
sudo ./scripts/arch-install.sh
```

### 打包

```bash
cd scripts
makepkg -si
```

## 安装到系统

```bash
# 下载模型
make download-model

# 生成所有二进制
make all

# 安装（二进制 + 模型 + PAM 模块 + 配置文件）
sudo make install

# PAM 配置
```

安装后需要配置 PAM 才能实现自动人脸认证。编辑对应服务文件，在 `auth` 区块开头加入：

```
auth sufficient pam_gohowdy.so
```

### PAM 服务配置

不同的认证场景对应不同的 PAM 服务文件：

| 场景 | PAM 服务文件 | 说明 |
|------|-------------|------|
| 终端登录、sudo | `/etc/pam.d/system-auth` | 通用认证 |
| KDE 屏幕锁屏 | `/usr/lib/pam.d/kde` | kscreenlocker 使用 |
| SDDM 登录 | `/etc/pam.d/sddm` | 显示管理器 |

建议在 `/usr/lib/pam.d/kde` 中配置，以支持 KDE Plasma 6 锁屏人脸解锁。

## 卸载

```bash
sudo make uninstall
```

> 注意：`make uninstall` 仅移除二进制和 PAM 模块，配置 `/etc/gohowdy` 和日志 `/var/log/gohowdy` 需手动删除（含人脸模型数据）。

## CLI 命令

```
gohowdy [-U USER] [--plain] [-y] <command> [args]

命令：
  add [label]    添加人脸模型 — 捕获摄像头画面并提取人脸特征保存
  list           列出已知模型 — 显示当前用户的所有人脸模型 ID 和标签
  remove <id>    移除指定模型 — 按 ID 删除单个人脸模型
  clear          清空所有模型 — 删除当前用户的所有人脸数据
  config         编辑配置文件 — 用默认编辑器打开 /etc/gohowdy/config.ini
  disable <0|1>  启用/禁用 GoHowdy — 临时开关人脸认证
  set <key> <val> 修改配置项 — 无需手动编辑配置文件
  snap           拍摄快照 — 从摄像头抓图并叠加调试信息
  test           测试摄像头 — 显示实时视频预览及人脸检测框
  update         更新模型 — 将嵌入的 OpenFace 模型解压到 /usr/share/gohowdy/
  version        版本信息

选项：
  -U, --user    指定目标用户（默认 $SUDO_USER）
  -y            跳过所有确认提示
  --plain       机器可读输出（无颜色/图标）
  -h, --help    显示帮助信息
```

## 配置

默认路径 `/etc/gohowdy/config.ini`：

```ini
[core]
detection-notice = false
no-confirmation = false
abort-if-ssh = true
abort-if-lid-closed = true
disabled = false
workaround = off

[video]
device-path = /dev/video0
certainty = 6.0
timeout = 4
dark-threshold = 60
max-height = 320
rotate = 0
```

关键参数：

| 参数 | 说明 | 默认 |
|------|------|------|
| `certainty` | L2 距离阈值（越低越严格） | 6.0 |
| `timeout` | 认证超时（秒） | 4 |
| `dark-threshold` | 暗帧阈值（百分比） | 60 |
| `device-path` | 摄像头设备 | `/dev/video0` |
| `workaround` | 密码绕过（`off`/`input`） | `off` |

> `certainty` 默认 6.0（阈值 0.6）。Pigo 检测框偏大且无面部对齐，OpenFace 编码距离较高，此值在安全性与可用性间取得平衡。如需更严格可调低至 4.0-5.0。

## 安装路径

`sudo make install` 后文件分布：

| 文件 | 目标路径 | 用途 |
|------|----------|------|
| `gohowdy` | `/usr/bin/gohowdy` | CLI 管理工具 |
| `gohowdy-auth` | `/usr/lib/gohowdy/gohowdy-auth` | 认证守护进程 |
| `pam_gohowdy.so` | `/lib/security/pam_gohowdy.so` （Arch: `/usr/lib/security/`） | PAM 模块 |
| `nn4.small2.v1.t7` | `/usr/share/gohowdy/` | OpenFace 模型（可选外部文件） |

运行时依赖路径（可被环境变量覆盖）：

| 路径 | 用途 | 覆盖环境变量 |
|------|------|------|
| `/etc/gohowdy/config.ini` | 配置文件 | `GOHOWDY_CONFIG_DIR` |
| `/etc/gohowdy/models/<user>.dat` | 人脸模型存储 | `GOHOWDY_MODELS_DIR` |
| `/var/log/gohowdy/` | 日志与快照 | `GOHOWDY_LOG_DIR` |
| `/usr/share/gohowdy/nn4.small2.v1.t7` | 外部模型文件（优先于嵌入数据） | — |

## 构建产物

```
build/
├── gohowdy           (35MB)  CLI 管理工具（嵌入模型数据）
├── gohowdy-auth      (34MB)  认证守护进程
└── pam_gohowdy.so    (3.1MB) PAM 模块
```

## 数据嵌入

Pigo cascade + OpenFace 模型通过 `//go:embed` 编译时直接打包进二进制。运行时按以下优先级加载：

1. `/usr/share/gohowdy/nn4.small2.v1.t7`（外部文件，`make install` 时安装）
2. 环境变量 `GOHOWDY_DATA_DIR` 指向的目录
3. 当前目录 `data/`
4. 嵌入数据（解压到 `~/.cache/gohowdy-data/`）

```bash
make download-model   # 下载模型到 data/
make all              # 拷贝到 internal/embed/ 后编译
```

## 目录结构

```
├── cmd/
│   ├── gohowdy/          CLI 主入口 (package main)
│   ├── gohowdy-auth/     认证守护进程
│   └── pam-gohowdy/      PAM 模块 (c-shared)
├── internal/
│   ├── camera/           摄像头捕获 (V4L2)
│   ├── cli/              CLI 子命令 (10个)
│   ├── compare/          核心比对引擎
│   ├── config/           INI 配置解析
│   ├── embed/            嵌入的模型数据
│   ├── enter/            uinput Enter 键
│   ├── face/             人脸检测 + 编码
│   ├── models/           模型 JSON 存储
│   ├── paths/            路径解析
│   ├── rubberstamp/      活体检测
│   └── snapshot/         快照生成
├── build/                构建产物
├── data/                 源数据文件
├── config/               测试配置
├── scripts/              安装脚本
│   ├── PKGBUILD          Arch Linux 打包
│   ├── arch-install.sh   手动安装脚本
│   └── arch-uninstall.sh 手动卸载脚本
├── .pc/                  自定义 pkg-config 文件
├── .pc-bin/              pkg-config 包装脚本
├── gocv.pc               GoCV pkg-config 配置
├── Makefile              构建与安装
└── test.sh               测试环境脚本
```

## 链接问题

- **OpenCV viz**：若系统 OpenCV 含 `libopencv_viz`（依赖 VTK），通过 `PKG_CONFIG` 包装脚本在编译时自动过滤。
- **OpenCV 版本**：Arch Linux 官方仓库已升级到 OpenCV 5，其 API 与 gocv v0.43.0 不兼容。需安装 OpenCV 4.x（见上文安装说明）。
- **库名变更**：OpenCV 5 中部分模块改名（`calib3d`→`calib`，`features2d`→`features`），使用 OpenCV 5 需同步更新 `.pc/opencv4.pc` 和 `gocv.pc`。

## 已知限制

- **Pigo 检测框偏大**：检测框为未对齐的方形区域，导致 OpenFace 编码距离较高。已通过收紧 15% 边界改善。
- **无面部对齐**：未实现眼部检测+仿射变换，编码一致性受限。
- **默认 certainty 6.0**：高于原始 Howdy 的 3.5（dlib 模型），反映 OpenFace + 无对齐的实际情况。

## 致谢

- [Howdy](https://github.com/boltgolt/howdy) — 原始 Python 实现
- [Pigo](https://github.com/esimov/pigo) — 纯 Go 人脸检测
- [GoCV](https://gocv.io/) — Go 版 OpenCV 绑定
- [OpenFace](https://cmusatyalab.github.io/openface/) — 人脸识别模型
- [OpenCode](https://opencode.ai) — AI 辅助开发重构
