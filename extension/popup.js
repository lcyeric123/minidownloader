const serverInput = document.getElementById('serverUrl');
const urlInput = document.getElementById('url');
const addBtn = document.getElementById('addBtn');
const downloadAllBtn = document.getElementById('downloadAll');
const clearListBtn = document.getElementById('clearList');
const listEl = document.getElementById('list');

let serverUrl = localStorage.getItem('minid_server') || 'http://localhost:9090';
serverInput.value = serverUrl;

serverInput.addEventListener('change', () => {
  serverUrl = serverInput.value.replace(/\/+$/, '');
  localStorage.setItem('minid_server', serverUrl);
});

function fmt(b) {
  if (!b || b < 0) return '--';
  if (b < 1024) return b + ' B';
  if (b < 1048576) return (b / 1024).toFixed(1) + ' KB';
  return (b / 1048576).toFixed(2) + ' MB';
}

function esc(s) {
  return s ? s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;') : '';
}

async function addDownload(url) {
  if (!url) return;
  try {
    await fetch(`${serverUrl}/api/add`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url })
    });
    poll();
  } catch (e) {
    console.error('新增下載失敗:', e);
  }
}

addBtn.addEventListener('click', () => {
  const url = urlInput.value.trim();
  if (url) {
    addDownload(url);
    urlInput.value = '';
  }
});

urlInput.addEventListener('keydown', (e) => {
  if (e.key === 'Enter') {
    const url = urlInput.value.trim();
    if (url) {
      addDownload(url);
      urlInput.value = '';
    }
  }
});

downloadAllBtn.addEventListener('click', async () => {
  try {
    const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
    if (tab && tab.url) {
      chrome.tabs.sendMessage(tab.id, { action: 'getLinks' }, (response) => {
        if (response && response.links) {
          response.links.forEach(link => addDownload(link));
        }
      });
    }
  } catch (e) {
    console.error('獲取頁面連結失敗:', e);
  }
});

clearListBtn.addEventListener('click', () => {
  localStorage.removeItem('minid_tasks');
  listEl.innerHTML = '<div class="empty">尚無下載任務</div>';
});

async function poll() {
  try {
    const res = await fetch(`${serverUrl}/api/list`);
    const list = await res.json();
    if (!list || !list.length) {
      listEl.innerHTML = '<div class="empty">尚無下載任務</div>';
      return;
    }
    listEl.innerHTML = list.map(t => `
      <div class="item">
        <div class="item-header">
          <span class="fname" title="${esc(t.url)}">${esc(t.filename)}</span>
          <span class="badge ${t.status}">${
            { pending: '等待中', downloading: '下載中', done: '完成', error: '失敗' }[t.status] || t.status
          }</span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" style="width:${t.pct.toFixed(1)}%"></div>
        </div>
        <div class="info">
          <span>${fmt(t.progress)} / ${fmt(t.total)}</span>
          <span>${t.pct.toFixed(1)}%</span>
        </div>
        ${t.error ? `<div style="color:#f87171;font-size:11px;margin-top:4px">${esc(t.error)}</div>` : ''}
      </div>
    `).join('');
  } catch (e) {
    listEl.innerHTML = '<div class="empty">無法連接伺服器</div>';
  }
}

setInterval(poll, 1000);
poll();
