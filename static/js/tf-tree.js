// TF Tree Functions
async function refreshTFTree() {
    try {
        const response = await fetch('/api/tf_tree');
        const data = await response.json();
        
        let content = '';
        if (data.tree) {
            content = `Method used: ${data.method || 'unknown'}\nFile: ${data.file || 'unknown'}\n\n${data.tree}`;
        } else if (data.error) {
            content = `Error: ${data.error}`;
        } else {
            content = 'No TF tree information available';
        }
        
        document.getElementById('tfTreeInfo').textContent = content;
    } catch (error) {
        console.error('Error refreshing TF tree:', error);
        document.getElementById('tfTreeInfo').textContent = 'Error: Could not fetch TF tree data';
    }
}

async function refreshTFStatus() {
    try {
        const response = await fetch('/api/tf_status');
        const data = await response.json();
        
        let statusContent = '';
        
        if (data.error) {
            statusContent = `Error: ${data.error}`;
        } else {
            statusContent = `TF Available: ${data.tf_available ? 'Yes' : 'No'}\n\n`;
            
            if (data.tf_topics && data.tf_topics.length > 0) {
                statusContent += `TF Topics:\n${data.tf_topics.map(topic => `  - ${topic}`).join('\n')}\n\n`;
            } else {
                statusContent += 'No TF topics found\n\n';
            }
            
            if (data.tf_nodes && data.tf_nodes.length > 0) {
                statusContent += `TF Nodes:\n${data.tf_nodes.map(node => `  - ${node}`).join('\n')}\n\n`;
            } else {
                statusContent += 'No TF nodes found\n\n';
            }
            
            if (data.methods_available && data.methods_available.length > 0) {
                statusContent += `Available Methods:\n${data.methods_available.map(method => `  - ${method}`).join('\n')}`;
            } else {
                statusContent += 'No TF methods available';
            }
        }
        
        document.getElementById('tfStatusContent').textContent = statusContent;
    } catch (error) {
        console.error('Error refreshing TF status:', error);
        document.getElementById('tfStatusContent').textContent = 'Error: Could not fetch TF status';
    }
}

async function refreshTFFramesFiles() {
    try {
        const response = await fetch('/api/tf_frames_files');
        const data = await response.json();
        
        const select = document.getElementById('framesFileSelect');
        select.innerHTML = '<option value="">Choose a frames file...</option>';
        
        if (data.files && data.files.length > 0) {
            data.files.forEach(filename => {
                const option = document.createElement('option');
                option.value = filename;
                option.textContent = filename;
                select.appendChild(option);
            });
        } else if (data.error) {
            console.error('Error listing frames files:', data.error);
        }
    } catch (error) {
        console.error('Error refreshing frames files:', error);
    }
}

async function loadFramesFile() {
    const filename = document.getElementById('framesFileSelect').value;
    if (!filename) return;
    
    try {
        const response = await fetch('/api/tf_frames_file', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({filename: filename})
        });
        const data = await response.json();
        
        if (data.content) {
            document.getElementById('tfTreeInfo').textContent = `File: ${data.filename}\n\n${data.content}`;
        } else if (data.error) {
            document.getElementById('tfTreeInfo').textContent = `Error: ${data.error}`;
        }
    } catch (error) {
        console.error('Error loading frames file:', error);
        document.getElementById('tfTreeInfo').textContent = 'Error: Could not load frames file';
    }
}

async function generateTFDiagram() {
    try {
        await fetch('/api/generate_tf_diagram');
        alert('Generating TF tree diagram! Check terminal output.');
    } catch (error) {
        console.error('Error generating TF diagram:', error);
        alert('Error generating TF diagram. Check console for details.');
    }
} 