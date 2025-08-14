// Terminal Functions
async function updateTerminalOutput() {
    try {
        const response = await fetch('/api/terminal_output');
        const data = await response.json();
        document.getElementById('terminalOutput').textContent = data.output;
    } catch (error) {
        console.error('Error updating terminal output:', error);
    }
}

function clearOutput() {
    document.getElementById('terminalOutput').textContent = '';
}

function copyOutput() {
    const output = document.getElementById('terminalOutput').textContent;
    navigator.clipboard.writeText(output).then(() => {
        alert('Output copied to clipboard!');
    });
} 