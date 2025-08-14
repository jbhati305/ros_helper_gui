// Lifecycle Functions
async function refreshLifecycleNodes() {
    try {
        const response = await fetch('/api/lifecycle_nodes');
        lifecycleNodes = await response.json();
        
        const lifecycleNodeList = document.getElementById('lifecycleNodeList');
        lifecycleNodeList.innerHTML = '';
        
        if (lifecycleNodes.length === 0) {
            lifecycleNodeList.innerHTML = `
                <div class="empty-state">
                    		<div class="empty-state-icon">•</div>
                    <div class="empty-state-text">No Lifecycle Nodes Found</div>
                    <div class="empty-state-subtext">Start some ROS2 lifecycle nodes to see them here</div>
                </div>
            `;
            return;
        }
        
        lifecycleNodes.forEach(node => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.onclick = function() {
                // Remove selected class from all cards
                document.querySelectorAll('#lifecycleNodeList .item-card').forEach(c => c.classList.remove('selected'));
                // Add selected class to this card
                this.classList.add('selected');
            };
            
            card.innerHTML = `
                		<div class="item-icon lifecycle">•</div>
                <div class="item-info">
                    <div class="item-name">${node}</div>
                    <div class="item-type">Lifecycle Node</div>
                </div>
                <div class="item-actions">
                    <button class="item-action-btn info" onclick="event.stopPropagation(); manageLifecycleNodeFromCard('${node}')">
                        Manage
                    </button>
                </div>
            `;
            lifecycleNodeList.appendChild(card);
        });
    } catch (error) {
        console.error('Error refreshing lifecycle nodes:', error);
        document.getElementById('lifecycleNodeList').innerHTML = `
            <div class="empty-state">
                		<div class="empty-state-icon">•</div>
                <div class="empty-state-text">Error Loading Lifecycle Nodes</div>
                <div class="empty-state-subtext">${error.message}</div>
            </div>
        `;
    }
}

function manageLifecycleNodeFromCard(node) {
    // Select the node in the radio buttons (if they exist)
    const radioButton = document.querySelector(`input[name="selectedLifecycleNode"][value="${node}"]`);
    if (radioButton) {
        radioButton.checked = true;
    }
    manageLifecycleNode();
}

async function manageLifecycleNode() {
    const selectedNode = document.querySelector('input[name="selectedLifecycleNode"]:checked');
    const action = document.getElementById('lifecycleAction').value;
    
    if (!selectedNode) {
        alert('Please select a lifecycle node');
        return;
    }

    try {
        await fetch('/api/lifecycle_manage', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({node: selectedNode.value, action: action})
        });
        alert(`${action.charAt(0).toUpperCase() + action.slice(1)} lifecycle node ${selectedNode.value}! Check terminal output.`);
    } catch (error) {
        console.error('Error managing lifecycle node:', error);
    }
} 