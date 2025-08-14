// Actions Functions
async function refreshActions() {
    try {
        const response = await fetch('/api/actions');
        actions = await response.json();
        
        const actionList = document.getElementById('actionList');
        actionList.innerHTML = '';
        
        if (actions.length === 0) {
            actionList.innerHTML = `
                <div class="empty-state">
                    		<div class="empty-state-icon">•</div>
                    <div class="empty-state-text">No Actions Found</div>
                    <div class="empty-state-subtext">Start some ROS2 action servers to see actions here</div>
                </div>
            `;
            return;
        }
        
        actions.forEach(action => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.onclick = function() {
                // Remove selected class from all cards
                document.querySelectorAll('#actionList .item-card').forEach(c => c.classList.remove('selected'));
                // Add selected class to this card
                this.classList.add('selected');
                showActionInfo(action);
            };
            
            card.innerHTML = `
                		<div class="item-icon action">•</div>
                <div class="item-info">
                    <div class="item-name">${action}</div>
                    <div class="item-type">Action</div>
                </div>
                <div class="item-actions">
                    <button class="item-action-btn info" onclick="event.stopPropagation(); showActionInfo('${action}')">
                        Info
                    </button>
                </div>
            `;
            actionList.appendChild(card);
        });
    } catch (error) {
        console.error('Error refreshing actions:', error);
        document.getElementById('actionList').innerHTML = `
            <div class="empty-state">
                		<div class="empty-state-icon">•</div>
                <div class="empty-state-text">Error Loading Actions</div>
                <div class="empty-state-subtext">${error.message}</div>
            </div>
        `;
    }
}

async function showActionInfo(action) {
    try {
        const response = await fetch('/api/action_info', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({action: action})
        });
        const data = await response.json();
        document.getElementById('actionInfo').textContent = data.info || data.error || 'No information available';
    } catch (error) {
        console.error('Error getting action info:', error);
    }
} 