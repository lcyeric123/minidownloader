package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type DownloadTask struct {
	ID       string
	URL      string
	Filename string
	Status   string
	Progress int64
	Total    int64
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

func (m *DownloadManager) Start(id string) {
	task := m.Get(id)
	if task == nil {
		return
	}
	go m.download(task)
}

func (m *DownloadManager) Get(id string) *DownloadTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tasks[id]
}

func (m *DownloadManager) download(task *DownloadTask) {
	m.mu.Lock()
	task.Status = "downloading"
	m.mu.Unlock()

	fmt.Printf("⬇️  開始下載: %s\n", task.Filename)

	client := &http.Client{Timeout: 0}
	resp, err := client.Get(task.URL)
	if err != nil {
		m.mu.Lock()
		task.Status = "error"
		m.mu.Unlock()
		fmt.Printf("❌ 下載失敗 %s: %v\n", task.Filename, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		m.mu.Lock()
		task.Status = "error"
		m.mu.Unlock()
		fmt.Printf("❌ 下載失敗 %s: HTTP %d\n", task.Filename, resp.StatusCode)
		return
	}

	m.mu.Lock()
	task.Total = resp.ContentLength
	m.mu.Unlock()

	out, err := os.Create(task.Filename)
	if err != nil {
		m.mu.Lock()
		task.Status = "error"
		m.mu.Unlock()
		fmt.Printf("❌ 無法建立檔案 %s: %v\n", task.Filename, err)
		return
	}
	defer out.Close()

	buf := make([]byte, 32*1024)
	var lastPrint time.Time

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
			m.mu.Lock()
			task.Progress += int64(n)
			m.mu.Unlock()

			if time.Since(lastPrint) > 200*time.Millisecond {
				m.mu.RLock()
				pct := float64(task.Progress) / float64(task.Total) * 100
				m.mu.RUnlock()
				fmt.Printf("\r📊 %s: %.1f%% (%.2f MB / %.2f MB)",
					task.Filename, pct,
					float64(task.Progress)/1024/1024,
					float64(task.Total)/1024/1024)
				lastPrint = time.Now()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			m.mu.Lock()
			task.Status = "error"
			m.mu.Unlock()
			fmt.Printf("\n❌ 下載中斷 %s: %v\n", task.Filename, err)
			return
		}
	}

	m.mu.Lock()
	task.Status = "done"
	m.mu.Unlock()
	fmt.Printf("\r✅ 完成: %s (%.2f MB)          \n", task.Filename, float64(task.Total)/1024/1024)
}

func printHelp() {
	fmt.Println("📦 minid - 迷你輕量下載器")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  minid <url1> <url2> ...")
	fmt.Println()
	fmt.Println("範例:")
	fmt.Println("  minid https://example.com/file1.zip https://example.com/file2.zip")
	fmt.Println()
	fmt.Println("特性:")
	fmt.Println("  • 多檔同時下載")
	fmt.Println("  • 進度顯示")
	fmt.Println("  • 自動使用 URL 中的檔名")
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		os.Exit(1)
	}

	for _, url := range args {
		task := manager.Add(url)
		manager.Start(task.ID)
	}

	// 等待所有下載完成
	for {
		allDone := true
		manager.mu.RLock()
		for _, task := range manager.tasks {
			if task.Status != "done" && task.Status != "error" {
				allDone = false
				break
			}
		}
		manager.mu.RUnlock()

		if allDone {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n🎉 所有下載完成！")
}
