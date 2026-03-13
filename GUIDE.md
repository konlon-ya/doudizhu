# 斗地主游戏 - 快速参考

## 🚀 快速启动

```bash
# 方法1：使用启动脚本
cd doudizhu
./start.sh

# 方法2：手动启动
cd doudizhu/backend
go mod download
go run main.go
```

然后在浏览器访问：http://localhost:8080

## 📁 项目结构详解

```
doudizhu/
│
├── backend/                    # Go 后端服务
│   ├── main.go                # 🔥 主入口：HTTP服务器 + WebSocket处理
│   │   └── GameServer         # 游戏服务器，管理所有游戏房间
│   │
│   ├── game/                  # 🎮 游戏核心逻辑
│   │   ├── card.go           # 卡牌定义（花色、点数、生成牌组）
│   │   ├── game.go           # 游戏流程（发牌、出牌、回合管理）
│   │   ├── hand.go           # 牌型判断（单张、对子、炸弹等）
│   │   └── game_test.go      # 单元测试
│   │
│   ├── websocket/            # 🔌 WebSocket 通信
│   │   └── hub.go            # Hub模式：管理所有客户端连接
│   │
│   ├── ai/                   # 🤖 AI 玩家
│   │   └── simple_ai.go      # 简单AI：基础出牌策略
│   │
│   └── go.mod                # Go 依赖管理
│
└── frontend/                  # 🎨 Web 前端
    ├── index.html            # 主页面（登录、等待、游戏界面）
    ├── css/
    │   └── style.css         # 样式（卡牌、动画、布局）
    └── js/
        └── game.js           # 游戏客户端（WebSocket、UI更新）
```

## 🎯 核心概念

### 1. 游戏流程

```
创建/加入游戏 → 等待玩家 → 开始游戏 → 发牌 → 确定地主 → 出牌回合 → 判断胜负
```

### 2. 数据流

```
客户端 (浏览器)
    ↕ WebSocket
Hub (连接管理器)
    ↕
GameServer (游戏服务器)
    ↕
Game (游戏实例)
```

### 3. 关键数据结构

#### Card (卡牌)
```go
type Card struct {
    Suit Suit  // 花色：0=♦ 1=♣ 2=♥ 3=♠ 4=王
    Rank Rank  // 点数：3-17 (3最小，大王最大)
}
```

#### Game (游戏)
```go
type Game struct {
    Players      []*Player  // 3个玩家
    LandlordCard []Card     // 地主牌（3张底牌）
    CurrentTurn  int        // 当前回合玩家索引
    LastPlay     []Card     // 上一次出的牌
    Status       string     // 游戏状态
}
```

#### Hand (牌型)
```go
type Hand struct {
    Cards []Card
    Type  HandType  // 牌型：单张、对子、三张、炸弹等
    Value int       // 用于比较大小
}
```

## 🔧 开发指南

### 添加新牌型

1. 在 `game/hand.go` 中添加牌型常量：
```go
const (
    // ... 现有牌型
    FourWithTwo HandType = iota  // 四带二
)
```

2. 在 `AnalyzeHand` 函数中添加判断逻辑：
```go
case 6:
    if isFourWithTwo(sortedCards) {
        hand.Type = FourWithTwo
        hand.Value = getFourValue(sortedCards)
    }
```

3. 实现判断函数：
```go
func isFourWithTwo(cards []Card) bool {
    // 判断逻辑
}
```

### 改进 AI 策略

在 `ai/simple_ai.go` 中修改 `DecidePlay` 方法：

```go
func (ai *SimpleAI) DecidePlay(lastPlay []game.Card) []game.Card {
    // 1. 分析当前局势
    // 2. 评估手牌
    // 3. 选择最优出牌
    // 4. 返回决策
}
```

### 添加新的 WebSocket 消息

1. 在客户端 (`js/game.js`) 添加发送方法：
```javascript
sendCustomMessage() {
    this.sendMessage('custom_type', {
        // 数据
    });
}
```

2. 在服务器 (`main.go`) 添加处理方法：
```go
case "custom_type":
    s.handleCustomMessage(client, msg.Data)
```

## 🧪 测试

```bash
# 运行所有测试
cd backend
go test ./...

# 运行特定包的测试
go test ./game

# 查看测试覆盖率
go test -cover ./game
```

## 📊 性能优化建议

1. **连接池** - 使用 sync.Pool 复用对象
2. **消息批处理** - 合并多个小消息
3. **压缩** - 启用 WebSocket 压缩
4. **缓存** - 缓存牌型判断结果

## 🐛 常见问题

### 问题1：WebSocket 连接失败
```
解决：检查服务器是否启动，端口8080是否被占用
```

### 问题2：出牌后没有反应
```
解决：检查浏览器控制台，查看是否有 JavaScript 错误
```

### 问题3：牌型判断错误
```
解决：在 game_test.go 中添加测试用例，验证逻辑
```

## 📚 学习资源

### Go 语言
- [Go 官方文档](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)

### WebSocket
- [gorilla/websocket 文档](https://pkg.go.dev/github.com/gorilla/websocket)
- [WebSocket API (MDN)](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket)

### 游戏开发
- 状态机模式
- 策略模式
- 观察者模式

## 🎓 练习建议

1. **初级** - 完善牌型判断，添加更多测试用例
2. **中级** - 实现完整的叫地主逻辑
3. **高级** - 开发智能 AI，使用蒙特卡洛树搜索

## 📝 代码注释说明

项目中的注释分为三类：

1. **功能注释** - 说明函数/结构体的作用
2. **逻辑注释** - 解释复杂的算法步骤
3. **TODO 注释** - 标记待完善的功能

## 🔐 安全建议

1. 生产环境修改 `CheckOrigin` 限制来源
2. 添加用户认证
3. 限制消息频率（防止刷屏）
4. 验证所有输入数据

## 📈 扩展方向

- [ ] 添加聊天功能
- [ ] 实现游戏回放
- [ ] 添加排行榜
- [ ] 支持多种游戏模式
- [ ] 移动端适配
- [ ] 添加音效和动画
- [ ] 实现观战功能
- [ ] 添加好友系统

---

**祝你学习愉快！🎉**
