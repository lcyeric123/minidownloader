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
	URL      string
	Filename string
}

type Progress struct {
	mu       sync.Mutex
	received int64
	total    int64
	done     bool
}

func (p *Progress) Update(n int64) {
	p.mu.Lock()
	p.received += n
	p.mu.Unlock()
}

func (p *Progress) SetTotal(t int64) {
	p.mu.Lock()
	p.total = t
	p.mu.Unlock()
}

func (p *Progress) Finish() {
	p.mu.Lock()
	p.done = true
	p.mu.Unlock()
}

func (p *Progress) GetStatus() (int64, int64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.received, p.total, p.done
}

func download(task DownloadTask, outputDir string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("⬇️  開始下載: %s\n", task.Filename)

	client := &http.Client{Timeout: 0}
	resp, err := client.Get(task.URL)
	if err != nil {
		fmt.Printf("❌ 下載失敗 %s: %v\n", task.Filename, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("❌ 下載失敗 %s: HTTP %d\n", task.Filename, resp.StatusCode)
		return
	}

	total := resp.ContentLength
	progress := &Progress{total: total}

	outPath := filepath.Join(outputDir, task.Filename)
	out, err := os.Create(outPath)
	if err != nil {
		fmt.Printf("❌ 無法建立檔案 %s: %v\n", outPath, err)
		return
	}
	defer out.Close()

	buf := make([]byte, 32*1024)
	var lastPrint time.Time

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
			progress.Update(int64(n))

			if time.Since(lastPrint) > 200*time.Millisecond {
				received, total, _ := progress.GetStatus()
				if total > 0 {
					pct := float64(received) / float64(total) * 100
					fmt.Printf("\r📊 %s: %.1f%% (%.2f MB / %.2f MB)",
						task.Filename, pct,
						float64(received)/1024/1024,
						float64(total)/1024/1024)
				}
				lastPrint = time.Now()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\n❌ 下載中斷 %s: %v\n", task.Filename, err)
			return
		}
	}

	progress.Finish()
	fmt.Printf("\r✅ 完成: %s (%.2f MB)          \n", task.Filename, float64(total)/1024/1024)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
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
		os.Exit(1)
	}

	outputDir := "."
	os.MkdirAll(outputDir, 0755)

	var tasks []DownloadTask
	for _, url := range args {
		filename := filepath.Base(url)
		if filename == "" || filename == "." || filename == "/" {
			filename = "download"
		}
		tasks = append(tasks, DownloadTask{URL: url, Filename: filename})
	}

	fmt.Printf("🚀 準備下載 %d 個檔案...\n\n", len(tasks))

	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go download(task, outputDir, &wg)
	}

	wg.Wait()
	fmt.Println("\n🎉 所有下載完成！")
}
