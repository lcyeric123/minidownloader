package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type DownloadTask struct {
	ID       string  `json:"id"`
	URL      string  `json:"url"`
	Filename string  `json:"filename"`
	Status   string  `json:"status"`
	Progress int64   `json:"progress"`
	Total    int64   `json:"total"`
	Error    string  `json:"error,omitempty"`
	Pct      float64 `json:"pct"`
}

type DownloadManager struct {
	mu    sync.RWMutex
	tasks map[string]*DownloadTask
	idSeq int
}

var manager = &DownloadManager{tasks: make(map[string]*DownloadTask)}

func (m *DownloadManager) Add(url string) *DownloadTask {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.idSeq++
	id := fmt.Sprintf("dl_%d", m.idSeq)
	filename := filepath.Base(url)
	if filename == "" || filename == "." || filename == "/" {
		filename = "download"
	}
	task := &DownloadTask{ID: id, URL: url, Filename: filename, Status: "pending"}
	m.tasks[id] = task
	return task
}

func (m *DownloadManager) Get(id string) *DownloadTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tasks[id]
}

func (m *DownloadManager) GetAll() []*DownloadTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var tasks []*DownloadTask
	for _, t := range m.tasks {
		tasks = append(tasks, t)
	}
	return tasks
}

func (m *DownloadManager) Start(id string) {
	task := m.Get(id)
	if task == nil {
		return
	}
	go func() {
		m.mu.Lock()
		task.Status = "downloading"
		m.mu.Unlock()

		client := &http.Client{Timeout: 0}
		resp, err := client.Get(task.URL)
		if err != nil {
			m.mu.Lock()
			task.Status = "error"
			task.Error = err.Error()
			m.mu.Unlock()
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			m.mu.Lock()
			task.Status = "error"
			task.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
			m.mu.Unlock()
			return
		}

		m.mu.Lock()
		task.Total = resp.ContentLength
		m.mu.Unlock()

		out, err := os.Create(task.Filename)
		if err != nil {
			m.mu.Lock()
			task.Status = "error"
			task.Error = err.Error()
			m.mu.Unlock()
			return
		}
		defer out.Close()

		buf := make([]byte, 32*1024)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				out.Write(buf[:n])
				m.mu.Lock()
				task.Progress += int64(n)
				if task.Total > 0 {
					task.Pct = float64(task.Progress) / float64(task.Total) * 100
				}
				m.mu.Unlock()
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				m.mu.Lock()
				task.Status = "error"
				task.Error = err.Error()
				m.mu.Unlock()
				return
			}
		}
		m.mu.Lock()
		task.Status = "done"
		task.Pct = 100
		m.mu.Unlock()
	}()
}

func apiAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "Invalid request", 400)
		return
	}
	task := manager.Add(req.URL)
	manager.Start(task.ID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func apiList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(manager.GetAll())
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	tmpl.Execute(w, nil)
}

var tmpl = template.Must(template.New("ui").Parse(`<!DOCTYPE html>
<html lang="zh-TW">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>MinID 下載器</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;background:#0f0f0f;color:#e0e0e0;min-height:100vh;display:flex;flex-direction:column;align-items:center;padding:40px 20px}
h1{font-size:28px;font-weight:600;margin-bottom:8px;background:linear-gradient(135deg,#667eea,#764ba2);-webkit-background-clip:text;-webkit-text-fill-color:transparent}
.sub{color:#888;margin-bottom:32px;font-size:14px}
.card{background:#1a1a1a;border:1px solid #2a2a2a;border-radius:12px;padding:24px;width:100%;max-width:600px;margin-bottom:20px}
.input-row{display:flex;gap:8px}
input[type=text]{flex:1;background:#0f0f0f;border:1px solid #333;border-radius:8px;padding:12px 16px;color:#fff;font-size:14px;outline:none;transition:border .2s}
input:focus{border-color:#667eea}
button{background:linear-gradient(135deg,#667eea,#764ba2);border:none;border-radius:8px;padding:12px 24px;color:#fff;font-size:14px;font-weight:600;cursor:pointer;transition:opacity .2s}
button:hover{opacity:.85}
button:disabled{opacity:.4;cursor:not-allowed}
.list{display:flex;flex-direction:column;gap:8px}
.item{background:#111;border:1px solid #222;border-radius:8px;padding:14px 16px}
.item-header{display:flex;justify-content:space-between;align-items:center;margin-bottom:8px}
.fname{font-weight:500;font-size:14px;color:#fff}
.badge{font-size:11px;padding:3px 8px;border-radius:4px;font-weight:600}
.badge.downloading{background:#1a3a1a;color:#4ade80}
.badge.done{background:#0a2a4a;color:#60a5fa}
.badge.error{background:#3a1a1a;color:#f87171}
.badge.pending{background:#2a2a1a;color:#facc15}
.progress-bar{height:6px;background:#222;border-radius:3px;overflow:hidden;margin-bottom:6px}
.progress-fill{height:100%;background:linear-gradient(90deg,#667eea,#764ba2);border-radius:3px;transition:width .3s}
.info{display:flex;justify-content:space-between;font-size:12px;color:#666}
.error-msg{color:#f87171;font-size:12px;margin-top:4px}
.empty{text-align:center;color:#555;padding:40px 0}
</style>
</head>
<body>
<h1>MinID 下載器</h1>
<p class="sub">迷你輕量多檔下載器</p>
<div class="card">
<div class="input-row">
<input type="text" id="url" placeholder="輸入下載網址..." onkeydown="if(event.key==='Enter')add()">
<button id="btn" onclick="add()">下載</button>
</div>
</div>
<div class="card">
<div class="list" id="list"><div class="empty">尚無下載任務</div></div>
</div>
<script>
async function add(){
const inp=document.getElementById('url');
const url=inp.value.trim();
if(!url)return;
document.getElementById('btn').disabled=true;
await fetch('/api/add',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({url})});
inp.value='';
document.getElementById('btn').disabled=false;
poll();
}
function fmt(b){if(!b||b<0)return'--';if(b<1024)return b+' B';if(b<1048576)return(b/1024).toFixed(1)+' KB';return(b/1048576).toFixed(2)+' MB'}
async function poll(){
const r=await fetch('/api/list');
const list=await r.json();
const el=document.getElementById('list');
if(!list||!list.length){el.innerHTML='<div class="empty">尚無下載任務</div>';return}
el.innerHTML=list.map(t=>'<div class="item">'+
'<div class="item-header"><span class="fname">'+esc(t.filename)+'</span><span class="badge '+t.status+'">'+
({pending:'等待中',downloading:'下載中',done:'完成',error:'失敗'}[t.status]||t.status)+'</span></div>'+
'<div class="progress-bar"><div class="progress-fill" style="width:'+t.pct.toFixed(1)+'%"></div></div>'+
'<div class="info"><span>'+fmt(t.progress)+' / '+fmt(t.total)+'</span><span>'+t.pct.toFixed(1)+'%</span></div>'+
(t.error?'<div class="error-msg">'+esc(t.error)+'</div>':'')+'</div>').join('');
}
function esc(s){return s?s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'):''}
setInterval(poll,500);
poll();
</script>
</body>
</html>`))

func main() {
	http.HandleFunc("/api/add", apiAdd)
	http.HandleFunc("/api/list", apiList)
	http.HandleFunc("/", serveUI)
	fmt.Println("🚀 MinID 下載器已啟動")
	fmt.Println("📡 http://localhost:9090")
	http.ListenAndServe(":9090", nil)
}
