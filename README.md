# Go Mock Server

用于 Flutter 短视频流页面的后端 mock 服务，接口形态接近抖音/视频号的上下滑 feed。

## 启动

```bash
go run .
```

默认端口是 `8080`，也可以通过环境变量覆盖：

```bash
PORT=9090 go run .
```

## 部署

### Vercel 部署

可以部署到 Vercel。Vercel 的 Go Framework Preset 支持标准 `net/http` 服务，这类 `main.go` 里启动 `http.ListenAndServe` 的 Go API 项目可以直接部署，不需要额外写 `/api` 目录。

当前项目已经满足关键要求：

- `main.go` 从 `PORT` 环境变量读取端口
- 项目根目录有 `go.mod`
- 接口使用标准库 `net/http`

如果 Vercel 没有自动识别，进入项目的 `Settings -> Build and Development Settings`，把 `Framework Preset` 设置为 `Go`。

使用 Vercel CLI：

```bash
npm i -g vercel
vercel login
vercel
```

生产部署：

```bash
vercel --prod
```

部署后接口地址类似：

```http
https://your-project.vercel.app/api/videos/feed?cursor=0&limit=6
```

如果要绑定自己的域名，可以在 Vercel 项目的 `Settings -> Domains` 添加域名，例如：

```text
api.example.com
```

然后按 Vercel 给出的 DNS 记录去域名服务商那里配置即可。配置完成后 Flutter 端可以直接请求：

```http
https://api.example.com/api/videos/feed?cursor=0&limit=6
```

### 1. 准备服务器和域名

你需要一台云服务器，例如 Linux 服务器，并把域名解析到服务器公网 IP。

DNS 里添加一条记录：

| 类型 | 主机记录 | 记录值 |
| --- | --- | --- |
| `A` | `api` | 你的服务器公网 IP |

假设域名是 `example.com`，接口域名就是 `api.example.com`。

### 2. 使用 Docker 运行服务

在服务器上进入项目目录：

```bash
docker build -t go-mock-server .
docker run -d --name go-mock-server --restart unless-stopped -p 8080:8080 go-mock-server
```

验证服务：

```bash
curl http://127.0.0.1:8080/health
curl "http://127.0.0.1:8080/api/videos/feed?cursor=0&limit=6"
```

### 3. 使用 Nginx 绑定域名

复制 `deploy/nginx-go-mock-server.conf` 到 Nginx 配置目录，并把里面的 `api.example.com` 改成你的真实域名。

常见路径：

```bash
sudo cp deploy/nginx-go-mock-server.conf /etc/nginx/conf.d/go-mock-server.conf
sudo nginx -t
sudo systemctl reload nginx
```

之后就可以访问：

```http
http://api.example.com/api/videos/feed?cursor=0&limit=6
```

### 4. 配置 HTTPS

如果服务器安装了 Certbot，可以用 Let's Encrypt 申请免费证书：

```bash
sudo certbot --nginx -d api.example.com
```

完成后接口地址改为：

```http
https://api.example.com/api/videos/feed?cursor=0&limit=6
```

## 接口

### 健康检查

```http
GET /health
```

### 视频流

```http
GET /api/videos/feed?cursor=0&limit=6
```

兼容别名：

```http
GET /api/feed/videos?cursor=0&limit=6
```

查询参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `cursor` | `0` | 游标，首次请求传 `0` 或不传，下一页使用响应里的 `next_cursor` |
| `limit` | `6` | 每页数量，范围 `1-20` |
| `refresh` | `false` | 传 `true` 模拟下拉刷新，从一个新的位置开始返回 |
| `delay_ms` | `0` | 模拟网络延迟，最大 `3000` |
| `error` | `false` | 传 `true` 模拟服务端错误 |

响应示例：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      {
        "id": "video_001",
        "title": "海边落日的一分钟",
        "description": "晚风、浪花和刚刚好的橘色天空",
        "video_url": "https://commondatastorage.googleapis.com/gtv-videos-bucket/sample/ForBiggerBlazes.mp4",
        "cover_url": "https://picsum.photos/seed/video-001/720/1280",
        "duration": 15,
        "width": 720,
        "height": 1280,
        "author": {
          "id": "user_101",
          "nickname": "小岛摄影",
          "avatar_url": "https://i.pravatar.cc/150?img=12",
          "verified": true
        },
        "music": {
          "id": "music_001",
          "title": "Sunset Walk",
          "author": "Mock Beats",
          "duration": 28
        },
        "stats": {
          "like_count": 12843,
          "comment_count": 348,
          "share_count": 911,
          "collect_count": 1209,
          "play_count": 231998
        },
        "tags": ["旅行", "海边", "治愈"],
        "is_liked": true,
        "is_collected": true,
        "created_at": "2026-04-20T18:30:00+08:00"
      }
    ],
    "next_cursor": "6",
    "has_more": true,
    "limit": 6
  }
}
```

### 视频详情

```http
GET /api/videos/{id}
```

例如：

```http
GET /api/videos/video_001
```
