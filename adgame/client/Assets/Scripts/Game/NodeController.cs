using UnityEngine;
using UnityEngine.UI;
using UnityEngine.EventSystems;

public class NodeController : MonoBehaviour, IPointerClickHandler
{
    [Header("Components")]
    public Image nodeImage;
    public Text nodeLabel;

    private MapNodeData nodeData;
    private GameController gameController;

    public void Initialize(MapNodeData data, GameController controller)
    {
        nodeData = data;
        gameController = controller;

        if (nodeLabel != null)
        {
            nodeLabel.text = data.id.ToString();
        }
    }

    public void OnPointerClick(PointerEventData eventData)
    {
        if (gameController != null && nodeData != null)
        {
            gameController.OnNodeClicked(nodeData.id);
        }
    }

    public void UpdateHighlight(System.Collections.Generic.List<int> availableMoves)
    {
        if (availableMoves == null || nodeImage == null) return;

        bool isAvailable = false;
        foreach (int moveId in availableMoves)
        {
            if (moveId == nodeData.id)
            {
                isAvailable = true;
                break;
            }
        }

        if (isAvailable && !nodeData.is_exit)
        {
            nodeImage.color = Color.green;
        }
        else
        {
            nodeImage.color = Color.white;
        }
    }

    public void SetAsEntry()
    {
        if (nodeImage != null)
        {
            nodeImage.color = Color.blue;
        }
    }

    public void SetAsExit()
    {
        if (nodeImage != null)
        {
            nodeImage.color = Color.red;
        }
    }
}
