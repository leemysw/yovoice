package platform

import (
	"os/exec"
	"runtime"
	"time"
)

// OpenURL 用系统默认程序打开地址；没有程序能打开时返回错误。
// 个别 Linux 桌面的 xdg-open 会等到程序退出才返回，等待几秒后视为已打开。
func OpenURL(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	ConfigureProcess(c)
	if e := c.Start(); e != nil {
		return e
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case e := <-done:
		return e
	case <-time.After(5 * time.Second):
		return nil
	}
}
