using System;
using System.Collections.Generic;
using UnityEngine;

[Serializable]
public class PositionData
{
    public int x;
    public int y;
}

[Serializable]
public class MapNodeData
{
    public int id;
    public PositionData position;
    public List<int> edges;
    public bool is_entry;
    public bool is_exit;
}

[Serializable]
public class GameMapData
{
    public List<MapNodeData> nodes;
}

[Serializable]
public class GameCharacterData
{
    public string role;
    public int node_id;
    public bool is_alive;
}

[Serializable]
public class GameStateData
{
    public string id;
    public GameMapData map;
    public GameCharacterData thief;
    public GameCharacterData catcher;
    public string current_turn;
    public bool is_over;
    public string winner;
    public int turn_count;
    public List<int> available_moves;
}
