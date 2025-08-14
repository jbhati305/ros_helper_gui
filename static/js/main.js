// Global variables
let workspaces = [];
let packages = [];
let nodes = [];
let commands = {};
let topics = [];
let actions = [];
let services = [];
let lifecycleNodes = [];
let echoProcesses = {};

// Tab management
function openTab(evt, tabName) {
    var i, tabcontent, tablinks;
    tabcontent = document.getElementsByClassName("tabcontent");
    for (i = 0; i < tabcontent.length; i++) {
        tabcontent[i].style.display = "none";
    }
    tablinks = document.getElementsByClassName("tablinks");
    for (i = 0; i < tablinks.length; i++) {
        tablinks[i].className = tablinks[i].className.replace(" active", "");
    }
    document.getElementById(tabName).style.display = "block";
    evt.currentTarget.className += " active";
}

// Initialize
window.onload = function() {
    refreshWorkspaces();
    refreshNodes();
    refreshTopics();
    refreshActions();
    refreshServices();
    refreshLifecycleNodes();
    refreshTFTree();
    refreshTFStatus();
    refreshTFFramesFiles();
    loadCommands();
    setInterval(updateTerminalOutput, 1000);
}; 