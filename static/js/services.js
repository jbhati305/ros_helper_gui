// Services Functions
async function refreshServices() {
    try {
        const response = await fetch('/api/services');
        services = await response.json();
        
        const serviceList = document.getElementById('serviceList');
        serviceList.innerHTML = '';
        
        if (services.length === 0) {
            serviceList.innerHTML = `
                <div class="empty-state">
                    		<div class="empty-state-icon">•</div>
                    <div class="empty-state-text">No Services Found</div>
                    <div class="empty-state-subtext">Start some ROS2 service servers to see services here</div>
                </div>
            `;
            return;
        }
        
        services.forEach(service => {
            const card = document.createElement('div');
            card.className = 'item-card';
            card.onclick = function() {
                // Remove selected class from all cards
                document.querySelectorAll('#serviceList .item-card').forEach(c => c.classList.remove('selected'));
                // Add selected class to this card
                this.classList.add('selected');
                showServiceInfo(service);
            };
            
            card.innerHTML = `
                		<div class="item-icon service">•</div>
                <div class="item-info">
                    <div class="item-name">${service}</div>
                    <div class="item-type">Service</div>
                </div>
                <div class="item-actions">
                    <button class="item-action-btn info" onclick="event.stopPropagation(); showServiceInfo('${service}')">
                        Info
                    </button>
                    <button class="item-action-btn echo" onclick="event.stopPropagation(); callServiceFromCard('${service}')">
                        Call
                    </button>
                </div>
            `;
            serviceList.appendChild(card);
        });
    } catch (error) {
        console.error('Error refreshing services:', error);
        document.getElementById('serviceList').innerHTML = `
            <div class="empty-state">
                		<div class="empty-state-icon">•</div>
                <div class="empty-state-text">Error Loading Services</div>
                <div class="empty-state-subtext">${error.message}</div>
            </div>
        `;
    }
}

async function showServiceInfo(service) {
    try {
        const response = await fetch('/api/service_info', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({service: service})
        });
        const data = await response.json();
        document.getElementById('serviceInfo').textContent = data.info || data.error || 'No information available';
    } catch (error) {
        console.error('Error getting service info:', error);
    }
}

function callServiceFromCard(service) {
    document.getElementById('callService').value = service;
    // Focus on the service type input for quick entry
    document.getElementById('serviceType').focus();
}

async function callService() {
    const service = document.getElementById('callService').value.trim();
    const serviceType = document.getElementById('serviceType').value.trim();
    const args = document.getElementById('serviceArgs').value.trim();
    
    if (!service || !serviceType) {
        alert('Please enter service name and type');
        return;
    }

    try {
        await fetch('/api/call_service', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({service: service, service_type: serviceType, args: args})
        });
        alert(`Calling service ${service}! Check terminal output.`);
    } catch (error) {
        console.error('Error calling service:', error);
    }
} 