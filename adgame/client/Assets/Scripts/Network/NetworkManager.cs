using System;
using System.Collections;
using System.Text;
using UnityEngine;
using UnityEngine.Networking;

public class NetworkManager : MonoBehaviour
{
    private const string BASE_URL = "http://localhost:8080/api";
    
    public static NetworkManager Instance { get; private set; }
    
    void Awake()
    {
        if (Instance == null)
        {
            Instance = this;
            DontDestroyOnLoad(gameObject);
        }
        else
        {
            Destroy(gameObject);
        }
    }
    
    // 创建新游戏
    public IEnumerator CreateGame(Action<GameStateData> onSuccess, Action<string> onError)
    {
        using (UnityWebRequest www = UnityWebRequest.Post($"{BASE_URL}/game/create", ""))
        {
            yield return www.SendWebRequest();
            
            if (www.result != UnityWebRequest.Result.Success)
            {
                onError?.Invoke($"Network Error: {www.error}");
                yield break;
            }
            
            string jsonResponse = www.downloadHandler.text;
            GameStateData gameState = JsonUtility.FromJson<GameStateData>(jsonResponse);
            onSuccess?.Invoke(gameState);
        }
    }
    
    // 获取游戏状态
    public IEnumerator GetGame(string gameId, Action<GameStateData> onSuccess, Action<string> onError)
    {
        using (UnityWebRequest www = UnityWebRequest.Get($"{BASE_URL}/game/get?id={gameId}"))
        {
            yield return www.SendWebRequest();
            
            if (www.result != UnityWebRequest.Result.Success)
            {
                onError?.Invoke($"Network Error: {www.error}");
                yield break;
            }
            
            string jsonResponse = www.downloadHandler.text;
            GameStateData gameState = JsonUtility.FromJson<GameStateData>(jsonResponse);
            onSuccess?.Invoke(gameState);
        }
    }
    
    // 玩家移动
    public IEnumerator PlayerMove(string gameId, int targetNodeId, Action<MoveResponseData> onSuccess, Action<string> onError)
    {
        string jsonData = $"{{\"target_node_id\": {targetNodeId}}}";
        
        using (UnityWebRequest www = new UnityWebRequest($"{BASE_URL}/game/move?id={gameId}", "POST"))
        {
            byte[] bodyRaw = Encoding.UTF8.GetBytes(jsonData);
            www.uploadHandler = new UploadHandlerRaw(bodyRaw);
            www.downloadHandler = new DownloadHandlerBuffer();
            www.SetRequestHeader("Content-Type", "application/json");
            
            yield return www.SendWebRequest();
            
            if (www.result != UnityWebRequest.Result.Success)
            {
                onError?.Invoke($"Network Error: {www.error}");
                yield break;
            }
            
            string jsonResponse = www.downloadHandler.text;
            MoveResponseData response = JsonUtility.FromJson<MoveResponseData>(jsonResponse);
            onSuccess?.Invoke(response);
        }
    }
}

[Serializable]
public class MoveResponseData
{
    public bool success;
    public string message;
    public GameStateData game_state;
}
