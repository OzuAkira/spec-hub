function toggleSidebar() {
    const sidebar = document.getElementById('sidebar');
    const btn = sidebar.querySelector('.toggle-btn');
    
    sidebar.classList.toggle('closed');
    
    if (sidebar.classList.contains('closed')) {
        btn.textContent = '☰'; // 閉じた時の文字
    }
    else {
        btn.textContent = '☰ サイドバー切替'; // 開いている時の文字
    }
}
