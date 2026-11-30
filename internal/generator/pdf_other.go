//go:build !unix

package generator

import "os/exec"

// killGroup — unix bo'lmagan tizimlarda faqat asosiy jarayon to'xtatiladi.
func killGroup(*exec.Cmd) {}
