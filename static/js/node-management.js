// Node Management Functions
async function refreshNodes() {
    try {
        const response = await fetch('/api/nodes');
        nodes = await response.json();
        
        const nodeList = document.getElementById('nodeList');
        nodeList.innerHTML = '';
        nodes.forEach(node => {
            const div = document.createElement('div');
            div.innerHTML = `<input type="checkbox" class="checkbox" value="${node}" id="node_${node}"> <label for="node_${node}">${node}</label>`;
            nodeList.appendChild(div);
        });
    } catch (error) {
        console.error('Error refreshing nodes:', error);
    }
}

async function killSelectedNodes() {
    const selectedNodes = Array.from(document.querySelectorAll('#nodeList input[type="checkbox"]:checked')).map(cb => cb.value);
    
    if (selectedNodes.length === 0) {
        alert('Please select nodes to kill');
        return;
    }

    try {
        await fetch('/api/kill_nodes', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({nodes: selectedNodes})
        });
        alert('Killing selected nodes!');
    } catch (error) {
        console.error('Error killing nodes:', error);
    }
}

async function killAllNodes() {
    try {
        await fetch('/api/kill_all_nodes');
        alert('Killing all nodes!');
    } catch (error) {
        console.error('Error killing all nodes:', error);
    }
} 