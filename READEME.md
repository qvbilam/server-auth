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