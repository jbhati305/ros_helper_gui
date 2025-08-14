// Topics Functions
async function refreshTopics() {
    try {
        const response = await fetch('/api/topics');
        topics = await response.json();
        
        const topicList = document.getElementById('topicList');
        topicList.innerHTML = '';
        
        if (topics.length === 0) {
            topicList.innerHTML = `
                <div class="empty-state">
                    		<div class="empty-state-icon">•</div>
                    <div class="empty-state-text">No Topics Found</div>
                    <div class="empty-state-subtext">Start some ROS2 nodes to see topics here</div>
                </div>
            `;
            return;
        }
        
        topics.forEach(topic => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.onclick = function() {
                // Remove selected class from all cards
                document.querySelectorAll('#topicList .item-card').forEach(c => c.classList.remove('selected'));
                // Add selected class to this card
                this.classList.add('selected');
                showTopicInfo(topic);
            };
            
            card.innerHTML = `
                		<div class="item-icon topic">•</div>
                <div class="item-info">
                    <div class="item-name">${topic}</div>
                    <div class="item-type">Topic</div>
                </div>
                <div class="item-actions">
                    <button class="item-action-btn info" onclick="event.stopPropagation(); showTopicInfo('${topic}')">
                        Info
                    </button>
                    <button class="item-action-btn echo" onclick="event.stopPropagation(); startEchoFromCard('${topic}')">
                        Echo
                    </button>
                </div>
            `;
            topicList.appendChild(card);
        });
    } catch (error) {
        console.error('Error refreshing topics:', error);
        document.getElementById('topicList').innerHTML = `
            <div class="empty-state">
                		<div class="empty-state-icon">•</div>
                <div class="empty-state-text">Error Loading Topics</div>
                <div class="empty-state-subtext">${error.message}</div>
            </div>
        `;
    }
}

async function showTopicInfo(topic) {
    try {
        const response = await fetch('/api/topic_info', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({topic: topic})
        });
        const data = await response.json();
        document.getElementById('topicInfo').textContent = data.info || data.error || 'No information available';
    } catch (error) {
        console.error('Error getting topic info:', error);
    }
}

function startEchoFromCard(topic) {
    // Find an empty echo window
    for (let i = 1; i <= 4; i++) {
        const echoInput = document.getElementById(`echoTopic${i}`);
        if (!echoInput.value.trim()) {
            echoInput.value = topic;
            startEcho(i);
            break;
        }
    }
}

async function startEcho(windowNum) {
    const topic = document.getElementById(`echoTopic${windowNum}`).value.trim();
    if (!topic) {
        alert('Please enter a topic name');
        return;
    }

    try {
        const response = await fetch('/api/start_echo', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({topic: topic, window: windowNum})
        });
        const data = await response.json();
        if (data.success) {
            echoProcesses[windowNum] = data.process_id;
            document.getElementById(`echoOutput${windowNum}`).textContent = `Started echoing ${topic}...\n`;
        } else {
            alert('Failed to start echo: ' + data.error);
        }
    } catch (error) {
        console.error('Error starting echo:', error);
    }
}

async function stopEcho(windowNum) {
    if (echoProcesses[windowNum]) {
        try {
            await fetch('/api/stop_echo', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({process_id: echoProcesses[windowNum]})
            });
            delete echoProcesses[windowNum];
            document.getElementById(`echoOutput${windowNum}`).textContent += 'Echo stopped.\n';
        } catch (error) {
            console.error('Error stopping echo:', error);
        }
    }
} 