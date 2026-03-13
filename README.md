# 斗地主游戏

一个基于 Go + WebSocket + Web 前端的斗地主游戏项目。

## 项目结构

```
doudizhu/
├── backend/              # Go 后端
│   ├── main.go          # 主服务器入口
│   ├── game/            # 游戏逻辑
│   │   ├── card.go      # 卡牌定义
│   │   ├── game.go      # 游戏核心逻辑
│   │   └── hand.go      # 牌型判断
│   ├── websocket/       # WebSocket 通信
│   │   └── hub.go       # WebSocket 管理器
│   ├── ai/              # AI 玩家
│   │   └── simple_ai.go # 简单 AI 实现
│   └── go.mod           # Go 模块依赖
└── frontend/            # Web 前端
    ├── index.html       # 主页面
    ├── css/
    │   └── style.css    # 样式文件
    └── js/
        └── game.js      # 游戏客户端逻辑
```

## 技术栈

### 后端
- **Go 1.21+** - 主要编程语言
- **gorilla/websocket** - WebSocket 支持
- **google/uuid** - 生成唯一 ID

### 前端
- **HTML5/CSS3** - 页面结构和样式
- **原生 JavaScript** - 游戏逻辑
- **WebSocket API** - 实时通信

## 功能特性

### 已实现
- ✅ 基础卡牌系统（54张牌）
- ✅ 游戏房间管理
- ✅ 玩家加入/创建游戏
- ✅ 自动发牌
- ✅ 基础牌型判断（单张、对子、三张、炸弹等）
- ✅ WebSocket 实时通信
- ✅ 简单 AI 玩家框架

### 待完善
- ⏳ 完整的牌型判断（飞机、连对、顺子等）
- ⏳ 叫地主逻辑
- ⏳ 游戏胜负判定
- ⏳ AI 智能出牌策略
- ⏳ 多房间支持
- ⏳ 游戏回放
- ⏳ 积分系统

## 快速开始

### 1. 安装依赖

确保已安装 Go 1.21 或更高版本。

```bash
cd backend
go mod download
```

### 2. 启动服务器

```bash
cd backend
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

### 3. 打开游戏

在浏览器中访问：
```
http://localhost:8080
```

### 4. 开始游戏

1. 输入你的名字
2. 点击"创建游戏"或"加入游戏"
3. 等待3个玩家加入
4. 点击"开始游戏"

## 核心代码说明

### 后端架构

#### 1. 卡牌系统 (`game/card.go`)
```go
// 定义了花色、点数、卡牌结构
type Card struct {
    Suit Suit // 花色：方块、梅花、红桃、黑桃、王
    Rank Rank // 点数：3-2-小王-大王
}
```

#### 2. 游戏逻辑 (`game/game.go`)
```go
// 游戏核心结构
type Game struct {
    Players      []*Player // 3个玩家
    LandlordCard []Card    // 地主牌（3张底牌）
    CurrentTurn  int       // 当前回合
    LastPlay     []Card    // 上一次出的牌
    Status       string    // 游戏状态
}
```

主要方法：
- `Start()` - 开始游戏，发牌
- `PlayCards()` - 玩家出牌
- `Pass()` - 玩家选择不出

#### 3. 牌型判断 (`game/hand.go`)
```go
// 分析牌型
func AnalyzeHand(cards []Card) Hand

// 判断是否能压过上家
func CanBeat(hand1, hand2 Hand) bool
```

支持的牌型：
- 单张、对子、三张
- 三带一、三带二
- 顺子、连对、飞机
- 炸弹、王炸

#### 4. WebSocket 管理 (`websocket/hub.go`)
```go
// Hub 管理所有 WebSocket 连接
type Hub struct {
    Clients    map[string]*Client // 所有客户端
    Register   chan *Client       // 注册通道
    Unregister chan *Client       // 注销通道
    Broadcast  chan []byte        // 广播通道
}
```

#### 5. AI 玩家 (`ai/simple_ai.go`)
```go
// 简单 AI 决策
func (ai *SimpleAI) DecidePlay(lastPlay []Card) []Card
```

### 前端架构

#### 游戏客户端 (`js/game.js`)
```javascript
class GameClient {
    // WebSocket 连接管理
    connectWebSocket()
    
    // 游戏操作
    createGame()    // 创建游戏
    joinGame()      // 加入游戏
    playCards()     // 出牌
    pass()          // 不出
    
    // UI 更新
    updateGameUI()  // 更新游戏界面
    renderMyCards() // 渲染手牌
}
```

## WebSocket 消息协议

### 客户端 → 服务器

```json
// 创建游戏
{"type": "create_game", "data": {}}

// 加入游戏
{"type": "join_game", "data": {"game_id": "xxx", "name": "玩家名"}}

// 开始游戏
{"type": "start_game", "data": {"game_id": "xxx"}}

// 出牌
{"type": "play_cards", "data": {"game_id": "xxx", "cards": [...]}}

// 不出
{"type": "pass", "data": {"game_id": "xxx"}}
```

### 服务器 → 客户端

```json
// 游戏创建成功
{"type": "game_created", "data": {"game_id": "xxx"}}

// 加入成功
{"type": "joined_game", "data": {"player_count": 2}}

// 游戏状态更新
{"type": "game_state", "data": {
    "my_cards": [...],
    "current_turn": 0,
    "last_play": [...],
    "status": "playing"
}}

// 错误消息
{"type": "error", "data": {"message": "错误信息"}}
```

## 开发建议

### 扩展牌型判断
在 `game/hand.go` 中完善 `AnalyzeHand` 函数，添加更多牌型：
- 四带二
- 飞机带翅膀
- 连对（更长）
- 顺子（更长）

### 改进 AI 策略
在 `ai/simple_ai.go` 中实现更智能的出牌策略：
- 记牌器
- 概率计算
- 出牌优先级
- 配合队友

### 添加叫地主逻辑
在 `game/game.go` 中添加：
- 叫地主流程
- 抢地主机制
- 地主倍数

### 多房间支持
在 `main.go` 中扩展：
- 房间列表
- 房间密码
- 观战功能

## 学习要点

### Go 语言特性
1. **结构体和方法** - 面向对象设计
2. **goroutine** - 并发处理 WebSocket 连接
3. **channel** - 协程间通信
4. **接口** - 抽象 AI 玩家

### WebSocket 通信
1. **连接管理** - Hub 模式
2. **消息序列化** - JSON 格式
3. **实时推送** - 游戏状态同步

### 游戏逻辑设计
1. **状态机** - 游戏流程控制
2. **规则引擎** - 牌型判断
3. **AI 决策** - 简单策略模式

## 常见问题

### Q: 如何添加更多玩家？
A: 修改 `game/game.go` 中的 `Players` 数组大小，并调整发牌逻辑。

### Q: 如何部署到服务器？
A: 
1. 编译：`go build -o doudizhu main.go`
2. 上传到服务器
3. 运行：`./doudizhu`
4. 配置反向代理（Nginx）

### Q: 如何支持 HTTPS？
A: 使用 `http.ListenAndServeTLS()` 并配置证书。

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 作者

学习项目 - 2026
