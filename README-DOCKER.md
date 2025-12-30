# Docker Build Instructions for Wave Terminal

## Server Mode (Web Server)

Build và chạy server mode (truy cập qua browser):

```bash
docker-compose up --build
```

Truy cập tại: http://localhost:8089

## Electron App Build

**Lưu ý**: Electron app build phức tạp hơn vì electron-builder cần chạy trên platform đích.

### Option 1: Build trên máy local (Khuyến nghị - Cách đơn giản nhất)

```bash
# Build tất cả artifacts và package Electron app
task package

# Output sẽ ở thư mục make/
# - macOS: Wave-macos-x64-0.13.1.zip, Wave-macos-arm64-0.13.1.zip
# - Linux: Wave-linux-x64-0.13.1.zip, Wave-linux-arm64-0.13.1.zip, .deb, .rpm, .AppImage, .snap
# - Windows: Wave-windows-x64-0.13.1.exe, Wave-windows-arm64-0.13.1.exe
```

### Option 2: Build artifacts trong Docker, package trên local

```bash
# Build artifacts trong Docker (binaries, frontend, tsunamiscaffold)
docker build -f Dockerfile.electron -t waveterm-electron-artifacts .

# Copy artifacts ra ngoài
docker create --name waveterm-temp waveterm-electron-artifacts
docker cp waveterm-temp:/app/dist ./dist
docker cp waveterm-temp:/app/pkg ./pkg
docker cp waveterm-temp:/app/schema ./schema
docker rm waveterm-temp

# Package trên máy local (electron-builder cần chạy trên platform đích)
task package
```

### Option 3: Build hoàn toàn trong Docker (Linux only, phức tạp)

```bash
docker-compose -f docker-compose.electron.yml up --build
```

**Lưu ý quan trọng**: 
- Electron app cần GUI để chạy (không thể chạy trong Docker container thông thường)
- Build trong Docker chỉ tạo artifacts, final packaging nên làm trên máy local
- Để chạy Electron app, cần cài đặt từ package trong `make/` directory
- electron-builder cần chạy trên platform đích (macOS để build macOS app, Linux để build Linux app, etc.)

## Tóm tắt

- **Server mode**: Dùng `docker-compose up` → truy cập qua browser
- **Electron app**: Dùng `task package` trên máy local → cài đặt từ `make/` directory

