# openlist-quark-scan

OpenList 夸克(Quark)驱动, 增加了**官网扫码登录**功能。

## 功能

- **官网扫码登录**: 不用手动粘贴 cookie, 在 OpenList Web 界面添加 Quark 存储时, 点击二维码用夸克App扫码即可自动获取完整 cookie(含 `__puus`)
- **cookie 真实性校验**: 自动校验 cookie 是否有效, 若扫码获取的 cookie 失效则自动回到扫码流程重新登录
- 基于 OpenList v4.2.5 的 `quark_uc` 驱动改造

## 文件

- `quark_uc/driver.go` — 驱动主逻辑 + 扫码登录 Init + cookie 校验
- `quark_uc/meta.go` — 配置字段(含扫码状态字段)
- `quark_uc/scan.go` — 官网扫码登录实现(生成二维码/轮询/换cookie)
- `quark_uc/types.go` — 响应数据结构
- `quark_uc/util.go` — 请求工具

## 安装(应用到 OpenList 项目)

1. 进入你的 OpenList 项目根目录
2. 复制本仓库 `quark_uc/` 目录到 `drivers/`:

```bash
cp -r quark_uc/ /path/to/OpenList/drivers/quark_uc/
```

3. 编译(注意 OpenList 前端需先下载到 `public/dist/`, 参考官方 build.sh)

```bash
CGO_ENABLED=0 go build -tags=jsoniter .
```

4. 重启 OpenList, 在 Web 界面添加 Quark 存储(不填 cookie), 扫码登录

## 扫码登录原理

- 调用夸克官网扫码接口 `uop.quark.cn/cas/ajax/getTokenForQrcodeLogin` 获取二维码 token
- 生成二维码图片, 通过 OpenList 的 `need verify` 机制展示给用户
- 轮询 `getServiceTicketByQrcodeToken` 获取扫码结果
- 用 service_ticket 换取完整 cookie(访问 `auth/pc/flush` 等接口)

## 注意事项

- 该驱动依赖 OpenList 项目(import `github.com/OpenListTeam/OpenList/v4/...`), 不能独立编译, 需放入 OpenList `drivers/` 目录使用
- 下载采用 OpenList 服务端代理模式, cookie 只在服务端使用, 不会暴露给下载用户
