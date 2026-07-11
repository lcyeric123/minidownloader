chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.action === 'getLinks') {
    const links = [];
    const extensions = [
      '.zip', '.tar', '.gz', '.rar', '.7z', '.tar.gz', '.tgz',
      '.exe', '.msi', '.dmg', '.deb', '.rpm', '.appimage',
      '.pdf', '.doc', '.docx', '.xls', '.xlsx', '.ppt', '.pptx',
      '.mp3', '.mp4', '.avi', '.mkv', '.mov', '.wmv',
      '.jpg', '.jpeg', '.png', '.gif', '.bmp', '.svg',
      '.iso', '.img', '.bin'
    ];

    document.querySelectorAll('a[href]').forEach(a => {
      const href = a.href;
      if (href && href.startsWith('http')) {
        const lower = href.toLowerCase();
        if (extensions.some(ext => lower.includes(ext))) {
          links.push(href);
        }
      }
    });

    sendResponse({ links: [...new Set(links)] });
  }
  return true;
});
