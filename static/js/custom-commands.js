// Custom Commands Functions
async function loadCommands() {
    try {
        const response = await fetch('/api/commands');
        commands = await response.json();
        
        const commandList = document.getElementById('commandList');
        commandList.innerHTML = '';
        Object.entries(commands).forEach(([name, cmd]) => {
            const div = document.createElement('div');
            div.innerHTML = `<input type="radio" name="selectedCommand" value="${name}" id="cmd_${name}"> <label for="cmd_${name}"><strong>${name}</strong>: ${cmd}</label>`;
            commandList.appendChild(div);
        });
    } catch (error) {
        console.error('Error loading commands:', error);
    }
}

async function addCommand() {
    const name = document.getElementById('newCommandName').value;
    const command = document.getElementById('newCommand').value;
    
    if (!name || !command) {
        alert('Please provide both name and command');
        return;
    }

    try {
        await fetch('/api/add_command', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({name: name, command: command})
        });
        document.getElementById('newCommandName').value = '';
        document.getElementById('newCommand').value = '';
        loadCommands();
        alert('Command added!');
    } catch (error) {
        console.error('Error adding command:', error);
    }
}

async function executeSelectedCommand() {
    const selectedCommand = document.querySelector('input[name="selectedCommand"]:checked');
    if (!selectedCommand) {
        alert('Please select a command to execute');
        return;
    }

    const commandName = selectedCommand.value;
    const command = commands[commandName];

    try {
        await fetch('/api/execute_command', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({command: command})
        });
        alert('Command executed! Check terminal output.');
    } catch (error) {
        console.error('Error executing command:', error);
    }
} 