using System;
using System.Collections;
using UnityEngine;
using UnityEngine.UI;

public class GameController : MonoBehaviour
{
    [Header("UI References")]
    public Text statusText;
    public Text turnText;
    public Button newGameButton;
    public GameObject gameOverPanel;
    public Text winnerText;
    public Button restartButton;  // 重新开始按钮
    public Button quitButton;     // 退出游戏按钮

    [Header("Map Settings")]
    public GameObject nodePrefab;
    public GameObject pathPrefab;
    public GameObject thiefPrefab;
    public GameObject catcherPrefab;
    public RectTransform mapContainer;

    private GameStateData currentGameState;
    private GameObject thiefObject;
    private GameObject catcherObject;
    private GameObject[] nodeObjects;
    private bool isPlayerTurn = true;

    void Start()
    {
        newGameButton.onClick.AddListener(StartNewGame);
        restartButton.onClick.AddListener(RestartGame);
        quitButton.onClick.AddListener(QuitGame);
        gameOverPanel.SetActive(false);
        // 不自动开始游戏，等待玩家点击按钮
        statusText.text = "点击「新游戏」按钮开始";
    }

    public void StartNewGame()
    {
        // 隐藏开始按钮（点击开始后就不再显示）
        newGameButton.gameObject.SetActive(false);
        
        gameOverPanel.SetActive(false);
        statusText.text = "正在创建游戏...";

        StartCoroutine(NetworkManager.Instance.CreateGame(
            (gameState) =>
            {
                currentGameState = gameState;
                InitializeMap();
                UpdateUI();
                statusText.text = "游戏开始！轮到你移动了";
            },
            (error) =>
            {
                statusText.text = $"错误: {error}";
            }
        ));
    }

    void InitializeMap()
    {
        // 清除旧地图
        if (nodeObjects != null)
        {
            foreach (var nodeObj in nodeObjects)
            {
                if (nodeObj != null) Destroy(nodeObj);
            }
        }
        
        // 清除路径和角色
        foreach (Transform child in mapContainer)
        {
            if (child.name.StartsWith("Path_") || child.name == "Thief" || child.name == "Catcher")
            {
                Destroy(child.gameObject);
            }
        }

        nodeObjects = new GameObject[currentGameState.map.nodes.Count];

        // 获取容器尺寸用于计算位置（基于中心点）
        float containerWidth = mapContainer.rect.width;
        float containerHeight = mapContainer.rect.height;
        
        // 网格参数：4x4，3个间隔
        int gridCols = 4;
        int gridRows = 4;
        float cellWidth = containerWidth * 0.22f;  // 单元格宽度（稍微缩小以适应16个节点）
        float cellHeight = containerHeight * 0.22f; // 单元格高度
        
        // 计算起始偏移（使网格居中）
        float gridTotalWidth = cellWidth * (gridCols - 1);
        float gridTotalHeight = cellHeight * (gridRows - 1);
        float startX = -gridTotalWidth / 2;   // 从左到右
        float startY = -gridTotalHeight / 2;  // 从下到上

        // 创建节点
        for (int i = 0; i < currentGameState.map.nodes.Count; i++)
        {
            MapNodeData nodeData = currentGameState.map.nodes[i];

            // 创建节点（UI 方式）
            GameObject nodeObj = Instantiate(nodePrefab, mapContainer);
            RectTransform nodeRect = nodeObj.GetComponent<RectTransform>();
            
            // 计算位置（基于网格坐标，居中显示）
            float x = startX + nodeData.position.x * cellWidth;
            float y = startY + nodeData.position.y * cellHeight;
            
            nodeRect.anchoredPosition = new Vector2(x, y);
            nodeRect.sizeDelta = new Vector2(50, 50);  // 节点大小
            nodeObj.name = $"Node_{nodeData.id}";

            NodeController nodeController = nodeObj.GetComponent<NodeController>();
            nodeController.Initialize(nodeData, this);

            // 标记入口和出口
            if (nodeData.is_entry)
            {
                nodeController.SetAsEntry();
            }
            else if (nodeData.is_exit)
            {
                nodeController.SetAsExit();
            }

            nodeObjects[i] = nodeObj;

            // 创建连接线（路径）
            foreach (int edgeId in nodeData.edges)
            {
                if (edgeId > nodeData.id) // 避免重复绘制
                {
                    CreatePath(nodeData, GetNodeById(edgeId), cellWidth, cellHeight, startX, startY);
                }
            }
        }

        // 创建角色
        CreateCharacters(cellWidth, cellHeight, startX, startY);
    }

    void CreatePath(MapNodeData fromNode, MapNodeData toNode, float cellWidth, float cellHeight, float startX, float startY)
    {
        if (fromNode == null || toNode == null) return;

        // 使用 UI Image 作为路径线
        GameObject pathObj = new GameObject("Path_" + fromNode.id + "_" + toNode.id);
        pathObj.transform.SetParent(mapContainer, false);
        
        Image pathImage = pathObj.AddComponent<Image>();
        pathImage.color = Color.white;

        RectTransform pathRect = pathObj.GetComponent<RectTransform>();
        
        float fromX = startX + fromNode.position.x * cellWidth;
        float fromY = startY + fromNode.position.y * cellHeight;
        float toX = startX + toNode.position.x * cellWidth;
        float toY = startY + toNode.position.y * cellHeight;

        // 计算线的中心点和角度
        float centerX = (fromX + toX) / 2;
        float centerY = (fromY + toY) / 2;
        float distance = Mathf.Sqrt(Mathf.Pow(toX - fromX, 2) + Mathf.Pow(toY - fromY, 2));
        float angle = Mathf.Atan2(toY - fromY, toX - fromX) * Mathf.Rad2Deg;

        pathRect.anchoredPosition = new Vector2(centerX, centerY);
        pathRect.sizeDelta = new Vector2(distance, 3);  // 线宽3像素
        pathRect.rotation = Quaternion.Euler(0, 0, angle);
    }

    void CreateCharacters(float cellWidth, float cellHeight, float startX, float startY)
    {
        // 创建小偷（玩家）
        MapNodeData thiefNode = GetNodeById(currentGameState.thief.node_id);
        if (thiefNode != null)
        {
            thiefObject = Instantiate(thiefPrefab, mapContainer);
            RectTransform thiefRect = thiefObject.GetComponent<RectTransform>();
            float x = startX + thiefNode.position.x * cellWidth;
            float y = startY + thiefNode.position.y * cellHeight;
            thiefRect.anchoredPosition = new Vector2(x, y);
            thiefRect.sizeDelta = new Vector2(35, 35);
            thiefObject.name = "Thief";
        }

        // 创建捕快（NPC）
        MapNodeData catcherNode = GetNodeById(currentGameState.catcher.node_id);
        if (catcherNode != null)
        {
            catcherObject = Instantiate(catcherPrefab, mapContainer);
            RectTransform catcherRect = catcherObject.GetComponent<RectTransform>();
            float x = startX + catcherNode.position.x * cellWidth;
            float y = startY + catcherNode.position.y * cellHeight;
            catcherRect.anchoredPosition = new Vector2(x, y);
            catcherRect.sizeDelta = new Vector2(35, 35);
            catcherObject.name = "Catcher";
        }
    }

    MapNodeData GetNodeById(int nodeId)
    {
        foreach (var node in currentGameState.map.nodes)
        {
            if (node.id == nodeId)
                return node;
        }
        return null;
    }

    public void OnNodeClicked(int nodeId)
    {
        if (currentGameState.is_over || currentGameState.current_turn != "thief")
        {
            statusText.text = "现在不是你的回合！";
            return;
        }

        // 检查是否是有效移动
        bool validMove = false;
        foreach (int move in currentGameState.available_moves)
        {
            if (move == nodeId)
            {
                validMove = true;
                break;
            }
        }

        if (!validMove)
        {
            statusText.text = "无效的移动位置！";
            return;
        }

        ExecutePlayerMove(nodeId);
    }

    void ExecutePlayerMove(int targetNodeId)
    {
        statusText.text = "移动中...";
        isPlayerTurn = false;

        StartCoroutine(NetworkManager.Instance.PlayerMove(currentGameState.id, targetNodeId,
            (response) =>
            {
                if (response.success)
                {
                    currentGameState = response.game_state;
                    UpdateCharacterPositions();
                    UpdateUI();
                    CheckGameOver();
                    isPlayerTurn = true;

                    if (!currentGameState.is_over)
                    {
                        statusText.text = "轮到你移动了";
                    }
                }
                else
                {
                    statusText.text = $"移动失败: {response.message}";
                    isPlayerTurn = true;
                }
            },
            (error) =>
            {
                statusText.text = $"网络错误: {error}";
                isPlayerTurn = true;
            }
        ));
    }

    void UpdateCharacterPositions()
    {
        // 获取容器尺寸（与 InitializeMap 相同的计算方式）
        float containerWidth = mapContainer.rect.width;
        float containerHeight = mapContainer.rect.height;
        
        int gridCols = 4;
        int gridRows = 4;
        float cellWidth = containerWidth * 0.22f;
        float cellHeight = containerHeight * 0.22f;
        
        float gridTotalWidth = cellWidth * (gridCols - 1);
        float gridTotalHeight = cellHeight * (gridRows - 1);
        float startX = -gridTotalWidth / 2;
        float startY = -gridTotalHeight / 2;

        // 更新小偷位置
        MapNodeData thiefNode = GetNodeById(currentGameState.thief.node_id);
        if (thiefNode != null && thiefObject != null)
        {
            RectTransform thiefRect = thiefObject.GetComponent<RectTransform>();
            float x = startX + thiefNode.position.x * cellWidth;
            float y = startY + thiefNode.position.y * cellHeight;
            thiefRect.anchoredPosition = new Vector2(x, y);
        }

        // 更新捕快位置
        MapNodeData catcherNode = GetNodeById(currentGameState.catcher.node_id);
        if (catcherNode != null && catcherObject != null)
        {
            RectTransform catcherRect = catcherObject.GetComponent<RectTransform>();
            float x = startX + catcherNode.position.x * cellWidth;
            float y = startY + catcherNode.position.y * cellHeight;
            catcherRect.anchoredPosition = new Vector2(x, y);
        }
    }

    void UpdateUI()
    {
        turnText.text = $"回合: {currentGameState.turn_count}";

        // 更新可用移动高亮
        if (nodeObjects != null)
        {
            foreach (var nodeObj in nodeObjects)
            {
                if (nodeObj != null)
                {
                    NodeController controller = nodeObj.GetComponent<NodeController>();
                    controller.UpdateHighlight(currentGameState.available_moves);
                }
            }
        }
    }

    void CheckGameOver()
    {
        if (currentGameState.is_over)
        {
            gameOverPanel.SetActive(true);

            if (currentGameState.winner == "thief")
            {
                winnerText.text = "恭喜你逃脱成功！";
                statusText.text = "你赢了！";
            }
            else
            {
                winnerText.text = "你被抓住了！";
                statusText.text = "游戏结束";
            }
        }
    }

    // 重新开始游戏
    public void RestartGame()
    {
        StartNewGame();
    }

    // 退出游戏（在编辑器中停止运行，在构建版本中退出应用）
    public void QuitGame()
    {
#if UNITY_EDITOR
        UnityEditor.EditorApplication.isPlaying = false;
#else
        Application.Quit();
#endif
    }
}
