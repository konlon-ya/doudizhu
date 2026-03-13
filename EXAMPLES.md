# 使用示例

## 场景1：本地测试（单人多窗口）

### 步骤：

1. **启动服务器**
```bash
cd doudizhu
./start.sh
```

2. **打开3个浏览器窗口**
- 窗口1：http://localhost:8080
- 窗口2：http://localhost:8080
- 窗口3：http://localhost:8080

3. **创建游戏（窗口1）**
- 输入名字："玩家1"
- 点击"创建游戏"
- 复制显示的游戏ID

4. **加入游戏（窗口2和3）**
- 输入名字："玩家2" / "玩家3"
- 点击"加入游戏"
- 粘贴游戏ID
- 点击"确认加入"

5. **开始游戏（窗口1）**
- 等待3个玩家都加入
- 点击"开始游戏"

6. **游戏进行**
- 查看自己的手牌
- 点击卡牌选中/取消选中
- 点击"出牌"或"不出"

## 场景2：代码学习路径

### 第1天：理解基础结构

1. **阅读卡牌系统**
```bash
# 查看卡牌定义
cat backend/game/card.go
```

关键点：
- 花色和点数的枚举
- Card 结构体
- NewDeck() 如何生成54张牌

2. **运行测试**
```bash
cd backend
go test ./game -v
```

观察测试输出，理解牌型判断逻辑。

### 第2天：理解游戏流程

1. **阅读游戏逻辑**
```bash
cat backend/game/game.go
```

关键点：
- Game 结构体包含哪些信息
- Start() 如何发牌
- PlayCards() 如何处理出牌

2. **修改测试**

在 `game_test.go` 中添加自己的测试：

```go
func TestMyCustomLogic(t *testing.T) {
    // 创建游戏
    g := NewGame("test")
    
    // 添加玩家
    p1 := &Player{ID: "1", Name: "测试玩家"}
    g.AddPlayer(p1)
    
    // 测试你的逻辑
}
```

### 第3天：理解 WebSocket 通信

1. **阅读 Hub 代码**
```bash
cat backend/websocket/hub.go
```

关键点：
- Hub 如何管理多个客户端
- channel 的使用（Register、Unregister、Broadcast）
- goroutine 如何处理并发

2. **查看消息流**

在 `main.go` 的 `handleMessage` 中添加日志：

```go
func (s *GameServer) handleMessage(client *websocket.Client, message []byte) {
    log.Printf("收到消息: %s", string(message))  // 添加这行
    // ... 原有代码
}
```

重启服务器，观察控制台输出。

### 第4天：理解前端逻辑

1. **阅读前端代码**
```bash
cat frontend/js/game.js
```

关键点：
- GameClient 类的结构
- WebSocket 连接如何建立
- 消息如何发送和接收
- UI 如何更新

2. **修改 UI**

在 `style.css` 中修改卡牌样式：

```css
.card {
    /* 修改卡牌大小 */
    width: 80px;
    height: 120px;
    /* 添加阴影效果 */
    box-shadow: 0 10px 20px rgba(0,0,0,0.5);
}
```

### 第5天：实现新功能

**任务：添加"提示"功能**

1. **后端添加提示逻辑** (`game/game.go`)

```go
// GetHint 获取出牌提示
func (g *Game) GetHint(playerIdx int) []Card {
    player := g.Players[playerIdx]
    
    // 如果没有上家的牌，提示出最小的单张
    if len(g.LastPlay) == 0 {
        return []Card{player.Cards[0]}
    }
    
    // 分析上家牌型，找到能压过的牌
    lastHand := AnalyzeHand(g.LastPlay)
    
    // 简单实现：找第一个能出的牌
    // TODO: 实现更智能的提示
    
    return nil
}
```

2. **前端添加提示按钮** (`index.html`)

```html
<div class="action-buttons">
    <button id="hint-btn" class="btn btn-info">提示</button>
    <button id="play-btn" class="btn btn-primary">出牌</button>
    <button id="pass-btn" class="btn btn-secondary">不出</button>
</div>
```

3. **前端添加提示逻辑** (`game.js`)

```javascript
// 在 initEventListeners 中添加
document.getElementById('hint-btn').addEventListener('click', () => {
    this.getHint();
});

// 添加新方法
getHint() {
    this.sendMessage('get_hint', {
        game_id: this.gameId
    });
}
```

4. **测试新功能**

重启服务器，点击"提示"按钮，查看效果。

## 场景3：调试技巧

### 后端调试

1. **添加详细日志**

```go
log.Printf("[DEBUG] 玩家 %d 出牌: %v", playerIdx, cards)
log.Printf("[DEBUG] 当前游戏状态: %+v", g)
```

2. **使用 Delve 调试器**

```bash
# 安装 delve
go install github.com/go-delve/delve/cmd/dlv@latest

# 启动调试
dlv debug main.go
```

### 前端调试

1. **浏览器控制台**

按 F12 打开开发者工具，查看：
- Console：JavaScript 日志和错误
- Network：WebSocket 消息
- Application：本地存储

2. **添加断点**

在 `game.js` 中添加：

```javascript
handleMessage(message) {
    debugger;  // 浏览器会在这里暂停
    console.log('收到消息:', message);
    // ...
}
```

## 场景4：性能测试

### 压力测试

创建 `test_client.go`：

```go
package main

import (
    "log"
    "github.com/gorilla/websocket"
)

func main() {
    // 创建100个客户端连接
    for i := 0; i < 100; i++ {
        go func(id int) {
            conn, _, err := websocket.DefaultDialer.Dial(
                "ws://localhost:8080/ws?id=test_"+string(id), nil)
            if err != nil {
                log.Fatal(err)
            }
            defer conn.Close()
            
            // 保持连接
            select {}
        }(i)
    }
    
    select {}
}
```

运行：
```bash
go run test_client.go
```

观察服务器内存和CPU使用情况。

## 场景5：部署到服务器

### 使用 Docker

1. **创建 Dockerfile**

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY backend/ .
RUN go mod download
RUN go build -o doudizhu main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/doudizhu .
COPY frontend/ ./frontend/
EXPOSE 8080
CMD ["./doudizhu"]
```

2. **构建和运行**

```bash
docker build -t doudizhu .
docker run -p 8080:8080 doudizhu
```

### 使用 Nginx 反向代理

```nginx
server {
    listen 80;
    server_name yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

## 总结

通过这些场景，你可以：

1. ✅ 理解项目的整体架构
2. ✅ 学习 Go 语言的实际应用
3. ✅ 掌握 WebSocket 实时通信
4. ✅ 实践游戏逻辑开发
5. ✅ 学会调试和测试技巧

**下一步建议：**
- 完善牌型判断逻辑
- 实现完整的叫地主流程
- 开发更智能的 AI
- 添加更多游戏功能

加油！🚀
