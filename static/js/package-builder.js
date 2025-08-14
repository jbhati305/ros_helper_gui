// Package Builder Functions
async function refreshWorkspaces() {
    try {
        const response = await fetch('/api/workspaces');
        workspaces = await response.json();
        const select = document.getElementById('workspaceSelect');
        select.innerHTML = '<option value="">Select workspace...</option>';
        workspaces.forEach(ws => {
            const option = document.createElement('option');
            option.value = ws;
            option.textContent = ws;
            select.appendChild(option);
        });
    } catch (error) {
        console.error('Error refreshing workspaces:', error);
    }
}

function setManualWorkspace() {
    const manualPath = document.getElementById('manualWorkspace').value.trim();
    if (manualPath) {
        document.getElementById('workspaceSelect').value = manualPath;
        loadPackages();
    } else {
        alert('Please enter a valid workspace path');
    }
}

async function loadPackages() {
    const workspace = document.getElementById('workspaceSelect').value;
    if (!workspace) return;

    try {
        const response = await fetch('/api/packages', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({workspace: workspace})
        });
        packages = await response.json();
        
        const packageList = document.getElementById('packageList');
        packageList.innerHTML = '';
        packages.forEach(pkg => {
            const button = document.createElement('button');
            button.className = 'package-button';
            button.textContent = pkg;
            button.onclick = function() {
                this.classList.toggle('selected');
            };
            packageList.appendChild(button);
        });
    } catch (error) {
        console.error('Error loading packages:', error);
    }
}

function selectAllPackages() {
    document.querySelectorAll('#packageList .package-button').forEach(btn => btn.classList.add('selected'));
}

function deselectAllPackages() {
    document.querySelectorAll('#packageList .package-button').forEach(btn => btn.classList.remove('selected'));
}

async function buildSelectedPackages() {
    const workspace = document.getElementById('workspaceSelect').value;
    const selectedPackages = Array.from(document.querySelectorAll('#packageList .package-button.selected')).map(btn => btn.textContent);
    
    if (!workspace || selectedPackages.length === 0) {
        alert('Please select workspace and packages');
        return;
    }

    try {
        await fetch('/api/build', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({workspace: workspace, packages: selectedPackages})
        });
        alert('Build started! Check terminal output.');
    } catch (error) {
        console.error('Error building packages:', error);
    }
} 