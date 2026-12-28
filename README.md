### 安装混淆文件
```shell
go install mvdan.cc/garble@latest

export PATH=$PATH:$(go env GOPATH)/bin

garble version
```

### 混淆二进制执行文件(Linux)
```shell
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 garble -literals -tiny build -o /data/wwwroot/auth/apps.bin main.go
```

### 配置服务
```shell
cat > /etc/systemd/system/server-auth.service <<'EOF'
[Unit]
Description=server-auth
After=network.target

[Service]
Type=simple
WorkingDirectory=/data/wwwroot/server-auth/exe
ExecStart=/data/wwwroot/server-auth/exe/apps.bin
Restart=on-failure
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF
```

### 服务启动
```shell
# 加载服务
systemctl daemon-reload
systemctl start server-auth
# 开机启动
systemctl enable server-auth
systemctl status server-auth
# 查看日志
journalctl -u server-auth -n 50 --no-pager
```