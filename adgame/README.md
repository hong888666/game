# 捕快抓小偷 - 游戏MVP

## 项目概述

这是一个回合制策略游戏，玩家扮演小偷试图逃脱，NPC捕快会追捕玩家。

### 游戏规则
1. 地图由 16 个节点（4x4 网格）和路径组成
2. 小偷（玩家）从入口开始，捕快（NPC）从出口开始
3. 回合制：玩家移动一步，NPC 根据 AI 移动一步
4. **胜利条件**：小偷到达出口节点（红色）
5. **失败条件**：小偷无路可走或被抓住

### 游戏特色
- 🎮 **4x4 地图**：16 个节点提供更多策略选择
- 🎯 **智能 AI**：NPC 使用贪心算法追捕玩家
- 🔄 **即时重玩**：游戏结束后可快速重新开始或退出
- 📱 **UI 界面**：基于 Unity UGUI 的现代化界面

---

## 技术架构

```
adgame/
├── server/                    # Go 服务端
│   ├── main.go                # 主程序（游戏逻辑 + API + AI）
│   └── go.mod                 # Go 模块配置
│
└── client/                    # Unity 客户端
    ├── Assets/
    │   ├── Prefabs/           # 预制体资源
    │   │   ├── Node.prefab    # 节点预制体
    │   │   ├── Thief.prefab   # 小偷预制体
    │   │   └── Catcher.prefab # 捕快预制体
    │   │
    │   └── Scripts/           # C# 脚本
    │       ├── DataModels/    # 数据模型
    │       │   └── GameData.cs
    │       ├── Network/       # 网络通信
    │       │   └── NetworkManager.cs
    │       └── Game/          # 游戏逻辑
    │           ├── GameController.cs
    │           └── NodeController.cs
    │
    ├── ProjectSettings/        # Unity 项目配置
    └── Packages/               # Unity 包管理
```

---

## 快速启动

### 前置要求

- **Go**: 1.21 或更高版本
- **Unity**: 2021.3 LTS 或更高版本（推荐使用 LTS 版本）
- **操作系统**: Windows / macOS / Linux

---

### 第一步：启动 Go 服务端

```bash
# 进入服务端目录
cd server

# 安装依赖（首次运行）
go mod tidy

# 启动服务端
go run main.go
```

成功启动后你会看到：
```
Server starting on port :8080
```

#### API 接口说明

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/game/create` | POST | 创建新游戏，返回初始游戏状态 |
| `/api/game/get?id={gameId}` | GET | 获取指定游戏的当前状态 |
| `/api/game/move?id={gameId}` | POST | 执行玩家移动（需要 JSON body: `{"target_node_id": int}`） |

#### 测试服务端是否正常

```bash
# 创建新游戏
curl -X POST http://localhost:8080/api/game/create

# 应返回包含 16 个节点的游戏状态 JSON
```

---

### 第二步：设置 Unity 客户端

#### 方式 A：打开现有项目（推荐）

项目已包含完整的 Unity 配置，直接用 Unity Hub 打开：

1. 打开 **Unity Hub**
2. 点击 **"Open"**（打开）
3. 选择 `client` 文件夹
4. 等待项目导入完成（首次可能需要几分钟）

#### 方式 B：创建新项目

如果需要从头创建：

1. 打开 **Unity Hub**
2. 点击 **"New"**（新建项目）
3. 选择 **"2D Core"** 模板
4. 设置项目名称和路径
5. 将 `client/Assets/Scripts` 文件夹复制到新项目的 `Assets` 目录

---

### 第三步：场景设置详解

#### 1️⃣ 创建 Canvas（画布）

1. 在 Hierarchy 右键 → **UI** → **Canvas**
2. **Canvas Scaler** 组件设置：
   - **UI Scale Mode**: `Scale With Screen Size`（随屏幕尺寸缩放）
   - **Reference Resolution**: X=`1920`, Y=`1080`
   - **Match**: `0.5`（宽高均衡）

#### 2️⃣ 创建 UI 元素

在 Canvas 下创建以下子对象：

##### MapContainer（地图容器）
- 右键 Canvas → **UI** → **Panel**
- 重命名为 `MapContainer`
- **Rect Transform**:
  - 锚点：center（居中）
  - 位置：X=`0`, Y=`0`
  - 尺寸：宽度 `600`, 高度 `500`
- **Image 组件**：
  - Source Image：`Background`（或 None）
  - Color：白色或浅灰色

##### StatusText（状态文本）
- 右键 Canvas → **UI** → **Text - TextMeshPro**（或 Legacy Text）
- 重命名为 `StatusText`
- **Rect Transform**:
  - 锚点：top-center（顶部居中）
  - 位置：X=`0`, Y=`-30`
  - 尺寸：宽度 `400`, 高度 `40`
- **Text 内容**：（留空，代码自动设置）

##### TurnText（回合文本）
- 复制 StatusText 并粘贴
- 重命名为 `TurnText`
- **位置**：Y=`-70`（在 StatusText 下方）

##### NewGameButton（开始按钮）
- 右键 Canvas → **UI** → **Button - TextMeshPro**
- 重命名为 `NewGameButton`
- **Rect Transform**:
  - 锚点：bottom-center（底部居中）
  - 位置：X=`0`, Y=`60`
  - 尺寸：宽度 `200`, 高度 `50`
- **子对象 Text**：改为 `"开始！"`

##### GameOverPanel（游戏结束面板）
- 右键 Canvas → **UI** → **Panel**
- 重命名为 `GameOverPanel`
- **重要**：默认取消勾选激活（Inspector 左上角的复选框）
- **Rect Transform**:
  - 锚点：stretch（拉伸填满）
  - Left/Top/Right/Bottom：全部设为 `0`
- **Image 组件**：
  - Color：白色 (RGBA: `255, 255, 255, 240`)
  - 作为半透明遮罩层覆盖地图

###### GameOverPanel 的子对象：

**WinnerText（结果文本）**
- 右键 GameOverPanel → **UI** → **Text - TextMeshPro**
- 重命名为 `WinnerText`
- **Rect Transform**:
  - 锚点：center（居中）
  - 位置：X=`0`, Y=`50`
  - 尺寸：宽度 `400`, 高度 `60`
- **字体大小**：28（醒目显示）

**RestartButton（重新开始按钮）**
- 右键 GameOverPanel → **UI** → **Button**
- 重命名为 `RestartButton`
- **Rect Transform**:
  - 位置：X=`-90`, Y=`-40`
  - 尺寸：宽度 `150`, 高度 `45`
- **子对象 Text**：改为 `"重新开始"`

**QuitButton（退出按钮）**
- 复制 RestartButton 并粘贴到 GameOverPanel 下
- 重命名为 `QuitButton`
- **位置**：X=`90`, Y=`-40`
- **子对象 Text**：改为 `"退出游戏"`

#### 3️⃣ 创建预制体（Prefabs）

所有预制体都放在 `Assets/Prefabs` 文件夹下。

##### Node Prefab（节点预制体）⭐ 重要

1. 在 Hierarchy 右键 → **UI** → **Button**（不是空 GameObject）
2. 重命名为 `Node`
3. **必须添加的组件**：
   - ✅ **Image** 组件（不是 SpriteRenderer！）
   - ✅ **Button** 组件（已有）
   - ✅ **NodeController** 脚本（拖拽添加）
4. **Image 设置**：
   - Source Image：`UISprite` 或圆形图片
   - Color：白色
5. **添加子对象 Text**：
   - 右键 Node → **UI** → **Text**
   - 字体大小：16
   - 对齐方式：居中
6. **Rect Transform**：
   - 尺寸：宽度 `50`, 高度 `50`
7. 将 Node 对象拖拽到 `Assets/Prefabs` 文件夹创建预制体
8. 删除 Hierarchy 中的 Node 对象

##### Thief Prefab（小偷预制体）

1. 右键 → **UI** → **Image**（不是 Button）
2. 重命名为 `Thief`
3. **Image 设置**：
   - Source Image：方形精灵
   - Color：**蓝色** (`R:0, G:100, B:255`)
4. **Rect Transform**：
   - 尺寸：宽度 `35`, 高度 `35`
5. 拖拽到 `Assets/Prefabs` 文件夹
6. 删除 Hierarchy 中的对象

##### Catcher Prefab（捕快预制体）

1. 同上步骤创建
2. 重命名为 `Catcher`
3. **Color：红色** (`R:255, G:50, B:50`)
4. 其他设置同 Thief

> ⚠️ **注意**：不需要 Path Prefab，路径由代码动态生成。

#### 4️⃣ 设置 GameController

1. 在 Hierarchy 右键 → **Create Empty**（创建空对象）
2. 重命名为 `GameManager`
3. 在 Inspector 中点击 **Add Component**（添加组件）
4. 搜索并添加 **GameController** 脚本
5. **分配引用**（将 Hierarchy 中的对象拖拽到对应字段）：

| 字段 | 拖入对象 |
|------|---------|
| **Status Text** | StatusText |
| **Turn Text** | TurnText |
| **New Game Button** | NewGameButton |
| **Game Over Panel** | GameOverPanel |
| **Winner Text** | WinnerText |
| **Restart Button** | RestartButton |
| **Quit Button** | QuitButton |
| **Node Prefab** | Assets/Prefabs/Node |
| **Thief Prefab** | Assets/Prefabs/Thief |
| **Catcher Prefab** | Assets/Prefabs/Catcher |
| **Map Container** | MapContainer |

#### 5️⃣ 设置 NetworkManager

1. 在 Hierarchy 右键 → **Create Empty**
2. 重命名为 `NetworkManager`
3. 添加 **NetworkManager** 脚本
4. 该脚本会在运行时自动初始化单例模式

#### 6️⃣ 最终 Hierarchy 结构

```
SampleScene
├── Main Camera
├── EventSystem（Unity 自动创建）
├── GameManager（带 GameController 脚本）
├── NetworkManager（带 NetworkManager 脚本）
└── Canvas
    ├── MapContainer（Panel）
    ├── StatusText（Text）
    ├── TurnText（Text）
    ├── NewGameButton（Button）
    └── GameOverPanel（Panel，默认隐藏）
        ├── WinnerText（Text）
        ├── RestartButton（Button）
        └── QuitButton（Button）
```

---

### 第四步：运行游戏

1. ✅ 确保 Go 服务端正在运行（终端显示 `Server starting on port :8080`）
2. ✅ 在 Unity 中点击工具栏的 **▶ Play 按钮**（变蓝表示运行中）
3. ✅ 看到 **StatusText 显示 "点击「新游戏」按钮开始"**
4. ✅ 点击 **"开始！"按钮**
5. ✅ 地图出现 16 个节点（4x4 网格）
6. ✅ 点击 **绿色高亮** 的节点移动小偷
7. 🎯 目标：到达 **红色出口节点**（右下角）获胜！

#### 游戏流程说明

| 阶段 | 界面状态 | 操作 |
|------|---------|------|
| 初始 | 显示开始按钮 | 点击 "开始！" |
| 游戏中 | 显示地图 + 回合数 | 点击绿色节点移动 |
| 胜利 | 弹出白色面板 + "恭喜你逃脱成功！" | 选择重新开始或退出 |
| 失败 | 弹出白色面板 + "你被抓住了！" | 选择重新开始或退出 |

#### 节点颜色说明

| 颜色 | 含义 |
|------|------|
| 🔵 蓝色 | 入口（小偷起始位置） |
| 🔴 红色 | 出口（目标位置） |
| 🟢 绿色 | 可移动的位置（高亮提示） |
| ⚪ 白色 | 普通节点 |

---

## 第一关地图设计

当前使用 **4x4 网格地图**（16 个节点）：

```
入口(0) ── (1) ── (2) ── (3)
  │         │         │         │
 (4) ── (5) ── (6) ── (7)
  │         │         │         │
 (8) ── (9) ──(10) ──(11)
  │         │         │         │
(12) ──(13) ──(14) ── 出口(15)

坐标布局：
(0,0) (1,0) (2,0) (3,0)
(0,1) (1,1) (2,1) (3,1)
(0,2) (1,2) (2,2) (3,2)
(0,3) (1,3) (2,3) (3,3)
```

- **小偷起始位置**：节点 0（左上角，蓝色）
- **捕快起始位置**：节点 15（右下角，红色出口）
- **最短路径长度**：6 步（需要合理规划路线）
- **总节点数**：16 个
- **连接方式**：每个节点连接上下左右相邻节点（边缘除外）

---

## NPC AI 逻辑

当前使用 **贪心算法（Greedy Algorithm）**：

1. 获取捕快当前位置的所有可移动邻居
2. 计算每个邻居到小偷的曼哈顿距离
3. 选择距离最近的节点作为目标
4. 如果多个节点距离相同，随机选择一个

**AI 特点**：
- ✅ 简单高效，响应速度快
- ✅ 能有效追捕玩家
- ❌ 可能陷入局部最优（未来可改进）

### 未来 AI 改进方向

- [ ] **A* 寻路算法**：计算最优追捕路径
- [ ] **预测算法**：预判玩家可能的移动
- [ ] **Python AI Agent**：集成机器学习模型
- [ ] **行为树系统**：实现复杂的决策逻辑
- [ ] **难度分级**：根据玩家水平调整 AI 强度

---

## 构建与部署

### WebGL 构建（浏览器运行）

1. **File** → **Build Settings...**
2. 选择平台：**WebGL**
3. 点击 **Switch Platform**（首次需要等待导入）
4. 勾选场景（确保 SampleScene 已添加）
5. 点击 **Build**
6. 选择输出文件夹（如 `build/webgl`）
7. 构建完成后会生成：
   ```
   build/webgl/
   ├── Build/           # 编译后的文件
   ├── Template/        # HTML 模板
   └── index.html       # 入口文件
   ```

#### 本地测试 WebGL

由于浏览器安全限制，本地测试需要启动 HTTP 服务器：

```bash
# Python 3
cd build/webgl
python3 -m http.server 8081

# 或使用 Node.js
npx http-server build/webgl -p 8081
```

然后访问：`http://localhost:8081`

#### ⚠️ CORS 跨域问题

WebGL 版本连接后端时可能遇到跨域限制。解决方案：

**方案 1：修改 Go 服务端支持 CORS**

在 `main.go` 中添加中间件：

```go
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        next(w, r)
    }
}
```

**方案 2：使用反向代理**

通过 Nginx 或其他代理服务器统一处理跨域。

### Standalone 构建（桌面应用）

1. **Build Settings** → 选择 **Windows / macOS / Linux**
2. 点击 **Build**
3. 生成的可执行文件可直接运行

### Android/iOS 构建

1. 安装对应的构建模块（Module）
2. **Build Settings** → 选择平台
3. 配置签名和权限
4. Build & Run

---

## 扩展功能（Roadmap）

### 近期计划
- [ ] **多关卡支持**：设计 3-5 个不同难度的地图
- [ ] **音效系统**：背景音乐 + 音效反馈
- [ ] **动画效果**：角色移动动画、粒子特效
- [ ] **计分系统**：根据回合数和剩余时间评分

### 中期计划
- [ ] **玩家信息系统**：注册、登录、历史记录
- [ ] **装备系统**：道具、技能卡牌
- [ ] **排行榜**：全球/好友排名
- [ ] **社交功能**：邀请好友对战

### 远期计划
- [ ] **Python AI Agent**：强化学习训练
- [ ] **多人在线**：实时对战模式
- [ ] **关卡编辑器**：玩家自定义地图
- [ ] **移动端优化**：触控操作适配

---

## 技术栈详情

| 层级 | 技术 | 版本要求 | 说明 |
|------|------|---------|------|
| **后端** | Go | 1.21+ | 高性能 HTTP 服务 |
| **前端** | Unity | 2021.3+ LTS | 跨平台游戏引擎 |
| **通信** | REST API | - | JSON 格式数据交换 |
| **UI 系统** | Unity UGUI | - | 基于 RectTransform 的 UI |
| **AI** | Go 实现 | - | 当前贪心算法 |
| **数据库** | 内存存储 | - | 单机模式无需持久化 |

---

## 开发注意事项

### 必读清单
- [x] **启动顺序**：必须先启动 Go 服务端，再运行 Unity
- [x] **端口占用**：确保 8080 端口未被占用
- [x] **Unity 版本**：建议使用 LTS 版本以获得最佳兼容性
- [x] **预制体组件**：必须使用 **UI Image**，不要用 SpriteRenderer

### 常见问题排查

#### 问题 1：Unity 运行后界面空白
**原因**：Canvas 尺寸太小或 UI 元素超出范围  
**解决**：检查 Canvas 的 Reference Resolution 是否设置为 1920x1080

#### 问题 2：点击开始按钮无反应
**原因**：Go 服务端未启动或网络连接失败  
**解决**：
1. 确认终端显示 `Server starting on port :8080`
2. 检查 Console 是否有红色错误
3. 尝试重启服务端

#### 问题 3：地图不显示或节点错位
**原因**：MapContainer 尺寸设置不当或预制体缺少组件  
**解决**：
1. 确保 MapContainer 宽高至少 600x500
2. 检查 Node 预制体是否有 Image 和 NodeController 组件

#### 问题 4：WebGL 构建后无法连接后端
**原因**：CORS 跨域限制  
**解决**：参考上方"构建与部署"章节的 CORS 解决方案

---

## 项目结构说明

### 关键文件说明

#### 服务端核心文件
- **main.go**：包含所有游戏逻辑
  - `CreateLevel1Map()`: 地图生成（第 74-110 行）
  - `NewGame()`: 游戏初始化（第 92-120 行）
  - `executeMove()`: 移动逻辑（第 146-197 行）
  - `npcMove()`: AI 决策（第 227-256 行）
  - HTTP Handlers: API 接口处理（第 318-407 行）

#### 客户端核心文件
- **GameController.cs**：主控制器
  - `StartNewGame()`: 开始新游戏（第 40-61 行）
  - `InitializeMap()`: 初始化地图 UI（第 63-142 行）
  - `CheckGameOver()`: 检查游戏结束（第 330-347 行）
  - `RestartGame()` / `QuitGame()`: 结束界面按钮（第 349-363 行）

- **NetworkManager.cs**：网络通信
  - `CreateGame()`: 创建游戏请求（第 27-43 行）
  - `PlayerMove()`: 发送移动指令（第 65-88 行）

- **GameData.cs**：数据模型定义
  - 所有 C# 类对应 JSON 数据结构

---

## 如何贡献

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

---

## License

本项目采用 MIT License - 查看 [LICENSE](LICENSE) 文件了解详情。

---

## 致谢

- **Unity Technologies** - 提供强大的游戏开发引擎
- **Go 团队** - 高效的后端语言
- **开源社区** - 各种工具和库的支持

---

## 联系方式

如有问题或建议，请提交 GitHub Issue。
