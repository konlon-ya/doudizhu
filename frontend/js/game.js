// 游戏客户端类
class GameClient {
    constructor() {
        this.ws = null; // WebSocket连接
        this.clientId = this.generateClientId(); // 客户端ID
        this.gameId = null; // 当前游戏ID
        this.playerName = ''; // 玩家名称
        this.myCards = []; // 我的手牌
        this.selectedCards = []; // 选中的牌
        this.gameState = null; // 游戏状态

        this.initEventListeners();
    }

    // 生成唯一的客户端ID
    generateClientId() {
        return 'client_' + Math.random().toString(36).substr(2, 9);
    }

    // 初始化事件监听
    initEventListeners() {
        // 创建游戏按钮
        document.getElementById('create-game-btn').addEventListener('click', () => {
            this.playerName = document.getElementById('player-name').value.trim();
            if (!this.playerName) {
                alert('请输入你的名字');
                return;
            }
            this.connectWebSocket();
            setTimeout(() => this.createGame(), 500);
        });

        // 加入游戏按钮
        document.getElementById('join-game-btn').addEventListener('click', () => {
            document.getElementById('join-game-form').style.display = 'block';
        });

        // 确认加入按钮
        document.getElementById('join-confirm-btn').addEventListener('click', () => {
            this.playerName = document.getElementById('player-name').value.trim();
            const gameId = document.getElementById('game-id-input').value.trim();
            
            if (!this.playerName) {
                alert('请输入你的名字');
                return;
            }
            if (!gameId) {
                alert('请输入游戏ID');
                return;
            }

            this.gameId = gameId;
            this.connectWebSocket();
            setTimeout(() => this.joinGame(gameId), 500);
        });

        // 复制链接按钮
        document.getElementById('copy-link-btn').addEventListener('click', () => {
            const shareLink = document.getElementById('share-link');
            shareLink.select();
            document.execCommand('copy');
            alert('链接已复制到剪贴板！');
        });

        // 出牌按钮
        document.getElementById('play-btn').addEventListener('click', () => {
            this.playCards();
        });

        // 不出按钮
        document.getElementById('pass-btn').addEventListener('click', () => {
            this.pass();
        });

        // 检查URL参数，自动加入游戏
        this.checkUrlParams();
    }

    // 检查URL参数
    checkUrlParams() {
        const urlParams = new URLSearchParams(window.location.search);
        const gameId = urlParams.get('game');
        
        if (gameId) {
            // 显示加入表单并自动填充游戏ID
            document.getElementById('game-id-input').value = gameId;
            document.getElementById('join-game-form').style.display = 'block';
        }
    }

    // 连接WebSocket
    connectWebSocket() {
        const wsUrl = `ws://localhost:8080/ws?id=${this.clientId}`;
        this.ws = new WebSocket(wsUrl);

        this.ws.onopen = () => {
            console.log('WebSocket连接成功');
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket错误:', error);
            alert('连接服务器失败，请检查服务器是否启动');
        };

        this.ws.onclose = () => {
            console.log('WebSocket连接关闭');
        };
    }

    // 处理服务器消息
    handleMessage(message) {
        console.log('收到消息:', message);

        switch (message.type) {
            case 'game_created':
                this.handleGameCreated(message.data);
                break;
            case 'joined_game':
            case 'player_joined':
                this.handleJoinedGame(message.data);
                break;
            case 'game_state':
                this.handleGameState(message.data);
                break;
            case 'player_disconnected':
                this.handlePlayerDisconnected(message.data);
                break;
            case 'error':
                this.handleError(message.data);
                break;
        }
    }

    // 处理玩家断开
    handlePlayerDisconnected(data) {
        alert(data.message);
        this.showScreen('login-screen');
        location.reload();
    }

    // 处理游戏创建成功
    handleGameCreated(data) {
        this.gameId = data.game_id;
        document.getElementById('current-game-id').textContent = this.gameId;
        
        // 生成分享链接
        const shareUrl = `${window.location.origin}${window.location.pathname}?game=${this.gameId}`;
        document.getElementById('share-link').value = shareUrl;
        
        this.showScreen('waiting-screen');
        
        // 自动加入游戏
        this.joinGame(this.gameId);
    }

    // 处理加入游戏成功
    handleJoinedGame(data) {
        document.getElementById('player-count').textContent = data.player_count;
        this.showScreen('waiting-screen');
        document.getElementById('current-game-id').textContent = this.gameId;
        
        // 更新分享链接
        const shareUrl = `${window.location.origin}${window.location.pathname}?game=${this.gameId}`;
        document.getElementById('share-link').value = shareUrl;
    }

    // 处理游戏状态更新
    handleGameState(data) {
        console.log('收到游戏状态:', data);
        console.log('状态:', data.status, '我的手牌数:', data.my_cards ? data.my_cards.length : 0);
        
        this.gameState = data;
        
        // 如果游戏进行中或已结束，更新游戏界面
        if (data.status === 'playing' || data.status === 'finished') {
            this.showScreen('game-screen');
            this.updateGameUI(data);
        }
    }

    // 处理错误消息
    handleError(data) {
        alert('错误: ' + data.message);
    }

    // 发送消息到服务器
    sendMessage(type, data) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({ type, data }));
        }
    }

    // 创建游戏
    createGame() {
        this.sendMessage('create_game', {});
    }

    // 加入游戏
    joinGame(gameId) {
        this.sendMessage('join_game', {
            game_id: gameId,
            name: this.playerName
        });
    }

    // 开始游戏
    startGame() {
        this.sendMessage('start_game', {
            game_id: this.gameId
        });
    }

    // 出牌
    playCards() {
        if (this.selectedCards.length === 0) {
            alert('请选择要出的牌');
            return;
        }

        this.sendMessage('play_cards', {
            game_id: this.gameId,
            cards: this.selectedCards
        });

        // 不要立即清空选中的牌，等服务器确认后再清空
    }

    // 不出（过）
    pass() {
        this.sendMessage('pass', {
            game_id: this.gameId
        });
    }

    // 更新游戏UI
    updateGameUI(state) {
        // 先检查游戏是否结束
        if (state.status === 'finished') {
            // 清空选中的牌
            this.selectedCards = [];
            
            // 更新手牌（可能为空）
            this.myCards = state.my_cards || [];
            this.renderMyCards();
            
            // 显示获胜提示
            this.showWinnerMessage(state);
            return;
        }
        
        // 清空选中的牌（服务器确认后）
        this.selectedCards = [];
        
        // 更新我的手牌
        this.myCards = state.my_cards || [];
        this.renderMyCards();

        // 保存玩家信息
        this.gameState = state;

        // 更新地主牌
        this.renderLandlordCards(state);

        // 更新上家出牌
        this.renderLastPlay(state.last_play);

        // 更新回合提示
        this.updateTurnIndicator(state);

        // 更新玩家名字和地主标识
        this.updatePlayerNames(state);

        // 显示游戏动作日志
        if (state.action_log) {
            document.getElementById('game-action-log').textContent = state.action_log;
        }
    }

    // 显示获胜消息
    showWinnerMessage(state) {
        const players = state.all_players || [];
        let winner = null;
        
        // 查找获胜者
        if (state.winner_idx !== undefined && players[state.winner_idx]) {
            winner = players[state.winner_idx];
        } else {
            // 查找手牌为空的玩家
            for (let i = 0; i < players.length; i++) {
                const myIndex = this.getMyPlayerIndex(state);
                if (i === myIndex && this.myCards.length === 0) {
                    winner = players[i];
                    break;
                }
            }
        }
        
        if (winner) {
            const turnMessage = document.getElementById('turn-message');
            turnMessage.textContent = `🎉 ${winner.Name} 获胜！`;
            turnMessage.style.color = '#00ff00';
            
            // 立即弹出提示
            alert(`游戏结束！${winner.Name} 获胜！`);
            
            // 2秒后返回首页
            setTimeout(() => {
                this.showScreen('login-screen');
                location.reload();
            }, 2000);
        }
    }

    // 渲染我的手牌
    renderMyCards() {
        const container = document.getElementById('my-cards');
        container.innerHTML = '';

        // 按点数排序
        this.myCards.sort((a, b) => a.Rank - b.Rank);

        this.myCards.forEach((card, index) => {
            const cardElement = this.createCardElement(card);
            cardElement.addEventListener('click', () => {
                this.toggleCardSelection(card, cardElement);
            });
            container.appendChild(cardElement);
        });
    }

    // 创建卡牌元素
    createCardElement(card) {
        const div = document.createElement('div');
        div.className = 'card';
        
        // 设置花色样式
        const suitClass = this.getSuitClass(card.Suit);
        div.classList.add(suitClass);

        // 设置卡牌内容
        const rankStr = this.getRankString(card.Rank);
        const suitStr = this.getSuitString(card.Suit);

        div.innerHTML = `
            <div class="card-rank">${rankStr}</div>
            <div class="card-suit">${suitStr}</div>
        `;

        return div;
    }

    // 获取花色类名
    getSuitClass(suit) {
        const suitMap = {
            0: 'diamond',
            1: 'club',
            2: 'heart',
            3: 'spade',
            4: 'joker'
        };
        return suitMap[suit] || '';
    }

    // 获取点数字符串
    getRankString(rank) {
        const rankMap = {
            3: '3', 4: '4', 5: '5', 6: '6', 7: '7', 8: '8', 9: '9',
            10: '10', 11: 'J', 12: 'Q', 13: 'K', 14: 'A', 15: '2',
            16: '小王', 17: '大王'
        };
        return rankMap[rank] || '';
    }

    // 获取花色字符串
    getSuitString(suit) {
        const suitMap = {
            0: '♦',
            1: '♣',
            2: '♥',
            3: '♠',
            4: ''
        };
        return suitMap[suit] || '';
    }

    // 切换卡牌选中状态
    toggleCardSelection(card, element) {
        const index = this.selectedCards.findIndex(c => 
            c.Suit === card.Suit && c.Rank === card.Rank
        );

        if (index > -1) {
            // 取消选中
            this.selectedCards.splice(index, 1);
            element.classList.remove('selected');
        } else {
            // 选中
            this.selectedCards.push(card);
            element.classList.add('selected');
        }
    }

    // 渲染地主牌
    renderLandlordCards(state) {
        const container = document.getElementById('landlord-cards-display');
        container.innerHTML = '';

        // 这里需要从服务器获取地主牌信息
        // 暂时显示占位符
        if (state.landlord_idx >= 0) {
            container.innerHTML = '<p style="color: #ffd700;">地主已确定</p>';
        }
    }

    // 更新回合提示
    updateTurnIndicator(state) {
        const players = state.all_players || [];
        const myIndex = this.getMyPlayerIndex(state);
        const currentTurn = state.current_turn;
        
        const turnMessage = document.getElementById('turn-message');
        
        if (currentTurn === myIndex) {
            turnMessage.textContent = '🎯 轮到你出牌了！';
            turnMessage.style.color = '#ffd700';
        } else if (players[currentTurn]) {
            turnMessage.textContent = `⏳ 等待 ${players[currentTurn].Name} 出牌...`;
            turnMessage.style.color = '#ffffff';
        }
    }

    // 渲染上家出牌
    renderLastPlay(lastPlay) {
        const container = document.getElementById('last-play-display');
        container.innerHTML = '';

        if (!lastPlay || lastPlay.length === 0) {
            container.innerHTML = '<p style="color: #ccc;">暂无出牌</p>';
            return;
        }

        lastPlay.forEach(card => {
            const cardElement = this.createCardElement(card);
            cardElement.style.transform = 'scale(0.8)';
            cardElement.style.cursor = 'default';
            container.appendChild(cardElement);
        });
    }

    // 更新其他玩家信息
    updateOtherPlayers(otherPlayers) {
        // 这里可以更新其他玩家的手牌数量等信息
        // 简化处理，暂时不实现
    }

    // 更新玩家名字和地主标识
    updatePlayerNames(state) {
        const players = state.all_players || [];
        const landlordIdx = state.landlord_idx;
        
        // 找到我的索引
        const myIndex = players.findIndex(p => p.ID === this.clientId);
        
        if (myIndex === -1 || players.length !== 3) return;
        
        // 计算其他玩家的位置（相对位置）
        const topIndex = (myIndex + 1) % 3;
        const leftIndex = (myIndex + 2) % 3;
        
        // 更新顶部玩家
        const topPlayer = players[topIndex];
        const topName = topPlayer.Name + (landlordIdx === topIndex ? ' 🎩地主' : ' 👨‍🌾农民');
        document.querySelector('.top-player .player-name').textContent = topName;
        document.querySelector('.top-player .card-count').textContent = 
            (state.other_players && state.other_players[0] ? state.other_players[0].card_count : 0) + '张';
        
        // 更新左侧玩家
        const leftPlayer = players[leftIndex];
        const leftName = leftPlayer.Name + (landlordIdx === leftIndex ? ' 🎩地主' : ' 👨‍🌾农民');
        document.querySelector('.left-player .player-name').textContent = leftName;
        document.querySelector('.left-player .card-count').textContent = 
            (state.other_players && state.other_players[1] ? state.other_players[1].card_count : 0) + '张';
        
        // 更新自己
        const myName = this.playerName + (landlordIdx === myIndex ? ' 🎩地主' : ' 👨‍🌾农民');
        document.querySelector('.right-player .player-name').textContent = myName;
        document.querySelector('.right-player .card-count').textContent = this.myCards.length + '张';
    }

    // 获取我的玩家索引
    getMyPlayerIndex(state) {
        const players = state.all_players || [];
        return players.findIndex(p => p.ID === this.clientId);
    }

    // 切换屏幕
    showScreen(screenId) {
        const screens = document.querySelectorAll('.screen');
        screens.forEach(screen => {
            screen.style.display = 'none';
        });
        document.getElementById(screenId).style.display = 'flex';
    }
}

// 页面加载完成后初始化游戏客户端
window.addEventListener('DOMContentLoaded', () => {
    const gameClient = new GameClient();
    console.log('游戏客户端初始化完成');
});
