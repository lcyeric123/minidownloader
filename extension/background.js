chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.create({
    id: 'minid-download',
    title: '使用 MinID 下載',
    contexts: ['link']
  });

  chrome.contextMenus.create({
    id: 'minid-download-page',
    title: '使用 MinID 下載頁面所有連結',
    contexts: ['page']
  });
});

chrome.contextMenus.onClicked.addListener((info, tab) => {
  if (info.menuItemId === 'minid-download') {
    chrome.storage.local.get('serverUrl', (data) => {
      const serverUrl = data.serverUrl || 'http://localhost:9090';
      fetch(`${serverUrl}/api/add`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: info.linkUrl })
      });
    });
  }

  if (info.menuItemId === 'minid-download-page') {
    chrome.tabs.sendMessage(tab.id, { action: 'getLinks' }, (response) => {
      if (response && response.links) {
        chrome.storage.local.get('serverUrl', (data) => {
          const serverUrl = data.serverUrl || 'http://localhost:9090';
          response.links.forEach(url => {
            fetch(`${serverUrl}/api/add`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ url })
            });
          });
        });
      }
    });
  }
});

chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.action === 'addDownload') {
    chrome.storage.local.get('serverUrl', (data) => {
      const serverUrl = data.serverUrl || 'http://localhost:9090';
      fetch(`${serverUrl}/api/add`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: request.url })
      }).then(() => sendResponse({ success: true }))
        .catch(e => sendResponse({ success: false, error: e.message }));
    });
    return true;
  }
});
