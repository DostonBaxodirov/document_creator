//go:build unix

package generator

import (
	"os/exec"
	"syscall"
)

// killGroup soffice ni alohida jarayonlar guruhida ishga tushiradi va vaqt
// tugaganda butun guruhni to'xtatadi: soffice skripti o'z ichida
// soffice.bin ni ishga tushiradi — faqat skriptni to'xtatish yetmaydi.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
